package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ao-data/albiondata-client/lib"
	_ "github.com/lib/pq"
)

func main() {
	dir := flag.String("dir", "ingest-data", "Directory containing *.json files produced by cmd/ingestserver.")
	dsn := flag.String("dsn", "postgres://localhost/albiondata?sslmode=disable", "PostgreSQL DSN.")
	flag.Parse()

	db, err := sql.Open("postgres", *dsn)
	if err != nil {
		log.Fatalf("unable to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("unable to reach database: %v", err)
	}

	loader := &dbLoader{db: db}

	if err := filepath.WalkDir(*dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(d.Name()) != ".json" {
			return nil
		}
		if err := loader.processFile(path); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	}); err != nil {
		log.Fatalf("fatal while processing directory: %v", err)
	}
}

type dbLoader struct {
	db *sql.DB
}

func (l *dbLoader) processFile(path string) error {
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	switch {
	case strings.Contains(path, "marketorders"):
		return l.ingestMarketOrders(payload, path)
	case strings.Contains(path, "markethistories"):
		return l.ingestMarketHistories(payload, path)
	case strings.Contains(path, "marketnotifications"):
		return l.ingestMarketNotifications(payload, path)
	default:
		// Try to detect by content.
		if strings.Contains(string(payload), `"Orders"`) {
			return l.ingestMarketOrders(payload, path)
		}
		if strings.Contains(string(payload), `"MarketHistories"`) {
			return l.ingestMarketHistories(payload, path)
		}
		if strings.Contains(string(payload), `"NotificationType"`) {
			return l.ingestMarketNotifications(payload, path)
		}
		log.Printf("skip %s (unknown payload type)", path)
		return nil
	}
}

func (l *dbLoader) ingestMarketOrders(payload []byte, path string) error {
	var upload lib.MarketUpload
	if err := json.Unmarshal(payload, &upload); err != nil {
		return fmt.Errorf("decode market orders: %w", err)
	}
	for _, order := range upload.Orders {
		if err := l.ensureCity(order.LocationID); err != nil {
			return err
		}
		if err := l.ensureItem(order.ItemID, order.GroupTypeId); err != nil {
			return err
		}
		if err := l.insertOrder(order); err != nil {
			return err
		}
	}
	log.Printf("imported %d market orders from %s", len(upload.Orders), path)
	return nil
}

func (l *dbLoader) ingestMarketHistories(payload []byte, path string) error {
	var upload lib.MarketHistoriesUpload
	if err := json.Unmarshal(payload, &upload); err != nil {
		return fmt.Errorf("decode market histories: %w", err)
	}

	if err := l.ensureCity(upload.LocationId); err != nil {
		return err
	}
	batchID, err := l.insertHistoryBatch(upload)
	if err != nil {
		return err
	}
	for _, point := range upload.Histories {
		if err := l.insertHistoryPoint(batchID, point); err != nil {
			return err
		}
	}
	log.Printf("imported %d history points from %s", len(upload.Histories), path)
	return nil
}

func (l *dbLoader) ingestMarketNotifications(payload []byte, path string) error {
	var env notificationEnvelope
	if err := json.Unmarshal(payload, &env); err != nil {
		return fmt.Errorf("decode notification envelope: %w", err)
	}

	switch env.NotificationType {
	case string(lib.SalesNotification):
		var notif lib.MarketSellNotification
		if err := json.Unmarshal(env.Notification, &notif); err != nil {
			return err
		}
		return l.insertNotification(env.NotificationType, notif.MailID, notif.ItemID, notif.LocationID, notif.Amount, notif.Price, float64(notif.TotalAfterTaxes), 0, notif.Expires)
	case string(lib.ExpiryNotification):
		var notif lib.MarketExpiryNotification
		if err := json.Unmarshal(env.Notification, &notif); err != nil {
			return err
		}
		return l.insertNotification(env.NotificationType, notif.MailID, notif.ItemID, notif.LocationID, notif.Amount, notif.Price, 0, notif.Sold, notif.Expires)
	default:
		return fmt.Errorf("unsupported notification type %q", env.NotificationType)
	}
}

func (l *dbLoader) ensureCity(location string) error {
	id, err := strconv.Atoi(location)
	if err != nil {
		return fmt.Errorf("invalid location id %q: %w", location, err)
	}
	_, err = l.db.Exec(`INSERT INTO cities (id) VALUES ($1) ON CONFLICT (id) DO NOTHING`, id)
	return err
}

func (l *dbLoader) ensureItem(typeID, groupType string) error {
	if strings.TrimSpace(typeID) == "" {
		return nil
	}
	_, err := l.db.Exec(`
		INSERT INTO items (type_id, group_type_id, last_seen_at)
		VALUES ($1, NULLIF($2,''), now())
		ON CONFLICT (type_id)
		DO UPDATE SET group_type_id = EXCLUDED.group_type_id, last_seen_at = EXCLUDED.last_seen_at`,
		typeID, groupType)
	return err
}

func (l *dbLoader) insertOrder(order *lib.MarketOrder) error {
	locationID, err := strconv.Atoi(order.LocationID)
	if err != nil {
		return fmt.Errorf("order %d invalid location id: %w", order.ID, err)
	}
	expiry := parseTime(order.Expires)
	var expires interface{}
	if expiry != nil {
		expires = *expiry
	} else {
		expires = nil
	}

	_, err = l.db.Exec(`
		INSERT INTO market_orders
		(order_id, item_type_id, location_id, quality_level, enchantment_level, unit_price_silver, amount_remaining, auction_type, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (order_id)
		DO UPDATE SET
			item_type_id = EXCLUDED.item_type_id,
			location_id = EXCLUDED.location_id,
			quality_level = EXCLUDED.quality_level,
			enchantment_level = EXCLUDED.enchantment_level,
			unit_price_silver = EXCLUDED.unit_price_silver,
			amount_remaining = EXCLUDED.amount_remaining,
			auction_type = EXCLUDED.auction_type,
			expires_at = EXCLUDED.expires_at,
			captured_at = now()`,
		order.ID,
		order.ItemID,
		locationID,
		order.QualityLevel,
		order.EnchantmentLevel,
		order.Price,
		order.Amount,
		order.AuctionType,
		expires,
	)
	return err
}

func (l *dbLoader) insertHistoryBatch(upload lib.MarketHistoriesUpload) (int64, error) {
	locationID, err := strconv.Atoi(upload.LocationId)
	if err != nil {
		return 0, fmt.Errorf("invalid location id %q: %w", upload.LocationId, err)
	}
	var batchID int64
	err = l.db.QueryRow(`
		INSERT INTO market_history_batches (albion_id, item_type_id, location_id, quality_level, timescale)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING batch_id`,
		upload.AlbionId,
		nil,
		locationID,
		upload.QualityLevel,
		upload.Timescale,
	).Scan(&batchID)
	if err != nil {
		return 0, err
	}
	return batchID, nil
}

func (l *dbLoader) insertHistoryPoint(batchID int64, point *lib.MarketHistory) error {
	_, err := l.db.Exec(`
		INSERT INTO market_history_points (batch_id, item_amount, silver_amount, tick_timestamp)
		VALUES ($1,$2,$3,$4)`,
		batchID,
		point.ItemAmount,
		point.SilverAmount,
		point.Timestamp,
	)
	return err
}

func (l *dbLoader) insertNotification(notificationType string, mailID int, itemID, locationID string, amount, unitPrice int, totalAfterTaxes float64, soldAmount int, expires string) error {
	if err := l.ensureCity(locationID); err != nil {
		return err
	}
	if err := l.ensureItem(itemID, ""); err != nil {
		return err
	}
	loc, err := strconv.Atoi(locationID)
	if err != nil {
		return err
	}
	expiry := parseTime(expires)
	var expiresAt interface{}
	if expiry != nil {
		expiresAt = *expiry
	}
	var total interface{}
	if totalAfterTaxes != 0 {
		total = totalAfterTaxes
	}
	var sold interface{}
	if soldAmount != 0 {
		sold = soldAmount
	}

	_, err = l.db.Exec(`
		INSERT INTO market_notifications
		(mail_id, notification_type, item_type_id, location_id, amount, unit_price_silver, total_after_taxes, sold_amount, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (mail_id)
		DO UPDATE SET
			notification_type = EXCLUDED.notification_type,
			item_type_id = EXCLUDED.item_type_id,
			location_id = EXCLUDED.location_id,
			amount = EXCLUDED.amount,
			unit_price_silver = EXCLUDED.unit_price_silver,
			total_after_taxes = EXCLUDED.total_after_taxes,
			sold_amount = EXCLUDED.sold_amount,
			expires_at = EXCLUDED.expires_at,
			captured_at = now()`,
		mailID,
		notificationType,
		itemID,
		loc,
		amount,
		unitPrice,
		total,
		sold,
		expiresAt,
	)
	return err
}

type notificationEnvelope struct {
	NotificationType string          `json:"NotificationType"`
	Notification     json.RawMessage `json:"Notification"`
}

func parseTime(input string) *time.Time {
	if strings.TrimSpace(input) == "" {
		return nil
	}
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, input); err == nil {
			return &t
		}
	}
	return nil
}
