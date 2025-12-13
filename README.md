<!-- [![CircleCI](https://circleci.com/gh/broderickhyman/albiondata-client/tree/master.svg?style=svg)](https://circleci.com/gh/broderickhyman/albiondata-client/tree/master) [![Go Report Card](https://goreportcard.com/badge/github.com/broderickhyman/albiondata-client)](https://goreportcard.com/report/github.com/broderickhyman/albiondata-client)
-->

# Albion Data - Client
Distributed client for the [Albion Online Data](https://www.albion-online-data.com/)
project.

A quick note on the legality of this application and if it
violates the Terms and Conditions for Albion Online. Here is
the response from SBI when asked if we are allowed to do
monitor network packets relating to Albion Online:
> Our position is quite simple. As long as you just look and
analyze we are ok with it. The moment you modify or manipulate
something or somehow interfere with our services we will react
(e.g. perma-ban, take legal action, whatever).

~ MadDave - Technical Lead for Albion Online

Source: https://forum.albiononline.com/index.php/Thread/51604-Is-it-allowed-to-scan-your-internet-trafic-and-pick-up-logs/?postID=512670#post512670

This client monitors local network traffic, identifies UDP packets
that contain relevant data for Albion Online, and ships the information
off to a central NATS server that anyone can subscribe to.

<!--
[Client download stats](https://www.somsubhra.com/github-release-stats/?username=broderickhyman&repository=albiondata-client)
-->

<!-- 
### Contributing
This process is run on a [DigitalOcean Droplet](https://www.digitalocean.com) in order to ensure almost perfect uptime and high performance for the users. If you find this project beneficial to you then please consider a donation, thanks!!

-->

# Contributions
Many thanks to the original developers:
- [Regner](https://github.com/Regner)
- [pcdummy](https://github.com/pcdummy)
- [Ultraporing](https://github.com/Ultraporing)


Many thanks also to [broderickhyman](https://github.com/broderickhyman) for picking up development and funding for the the last few years of the project!

As of 2023-01-01, [Stanx](https://github.com/phendryx) is the primary maintainer and provides funding of the related projects.  

[Walkynn](https://github.com/walkeralencar) has been a long time maintainer of different aspets of the project as well.

# Downloads
Downloads can be found here: https://github.com/ao-data/albiondata-client/releases

Stats for the client releases can be viewed [here](https://tooomm.github.io/github-release-stats/?username=ao-data&repository=albiondata-client).
## Running on Mac

### Running from the Finder
1. Download the latest `albiondata-client-amd64-mac.zip` file from [the Releases page](https://github.com/ao-data/albiondata-client/releases)
2. Unzip that file from the Finder
3. Enter the `albiondata-client` folder.
4. Double click the `run.command` file. It will ask for your password for permissions reasons.

### Running from the Terminal
1. Download the latest `update-darwin-amd64.gz` file from [the Releases page](https://github.com/ao-data/albiondata-client/releases)
2. Unzip that file from the Finder or with `gunzip update-darwin-amd64.gz`
3. The unzipped `albiondata-client` file is a Golang binary file. You'll need to make this file executable so it can be run directly. You can do this from your Terminal with: `chmod +x albiondata-client`
4. Run the client from your Terminal with `./albiondata-client`

## Running on Debian or Debian based distros

### Install app binary
<sup>`~/.local/bin` requires systemd. If you don't roll with systemd use something else. </sup>

1. Create ~/.local/bin folder: `mkdir -p ~/.local/bin`
2. Download latest `update-linux-amd64.gz` version from [the Releases page](https://github.com/ao-data/albiondata-client/releases)  
`curl -L https://github.com/ao-data/albiondata-client/releases/latest/download/update-linux-amd64.gz -o - | gzip -d > ~/.local/bin/albiondata-client`
3. Give user execution permission: `chmod u+x ~/.local/bin/albiondata-client`

### Install dependency libpcap

```bash
sudo apt install libpcap-dev
```

### Give binary permission to capture network traffic

To allow binary to capture data without using sudo

```bash
sudo setcap cap_net_raw,cap_net_admin=eip ~/.local/bin/albiondata-client
```

# Related Projects
- [albiondata-deduper-dotNet](https://github.com/ao-data/albiondata-deduper-dotNet)
- [albiondata-sql-dotNet](https://github.com/ao-data/albiondata-sql-dotNet)
- [albiondata-api-dotNet](https://github.com/ao-data/albiondata-api-dotNet)
- [AlbionData.Models](https://github.com/ao-data/albiondata-models-dotNet) [![NuGet](https://img.shields.io/nuget/v/AlbionData.Models.svg)](https://www.nuget.org/packages/AlbionData.Models/)
- [albion-data-website](https://github.com/ao-data/albion-data-website)

# Contact Us
The best way to get in touch with us is on the Albion Online Fansites Discord server in either the #proj-albiondata or the #developers channel. A permanent invite link can be found here: [https://discord.gg/TjWdq24](https://discord.gg/TjWdq24)

# Developer Setup
### Mac/Linux Setup
- Install go
- Build the project (Go modules will download automatically)

### Windows Setup
[Windows Setup Guide](https://github.com/ao-data/albiondata-client/wiki/Building-in-Windows)

## Local Ingest Server
The repository now contains a tiny HTTP collector that accepts the same POSTs the client normally sends to albion-online-data.com. This makes it easy to inspect the captured payloads locally.

```bash
go run ./cmd/ingestserver --port 8081 --out ./ingest-data
```

The server writes each request body to a timestamped JSON file under the directory provided with `--out` and reports activity in the terminal. To wire the client to it, override the ingest URL when starting the sniffer:

```bash
./albiondata-client -i http://localhost:8081
```

Every topic will be sent as a POST to `/{topic}` and recorded locally for later analysis.

## Stocker les données dans une base
Un schéma SQL prêt à l’emploi est disponible dans `db/schema.sql`. Il couvre les villes, les types d’items, les ordres du marché, les historiques et les notifications (sell/expiry). Pour l’initialiser dans PostgreSQL :

```bash
createdb albiondata
psql albiondata -f db/schema.sql
```

Ensuite parse les fichiers JSON produits par `cmd/ingestserver` et insère‐les dans les tables correspondantes (`market_orders`, `market_history_batches` + `market_history_points`, `market_notifications`). Chaque ordre possède son `AuctionType` (offer/request) et référence une ville (`LocationId`) ainsi qu’un item (`ItemTypeId`). Les historiques sont enregistrés par batch dans `market_history_batches` puis détaillés point par point dans `market_history_points`, ce qui correspond exactement au format `MarketHistories` reçu par l’app.

Un utilitaire Go `cmd/importer` automatise la conversion des fichiers générés dans `ingest-data/` vers PostgreSQL :

```bash
# Nécessite la variable d'environnement GOPATH configurée et un accès à PostgreSQL.
go run ./cmd/importer --dir ingest-data --dsn "postgres://user:pass@localhost/albiondata?sslmode=disable"
```

L'importeur détecte automatiquement le type de chaque fichier (`marketorders`, `markethistories`, `marketnotifications`) et effectue des `UPSERT` dans les tables décrites ci-dessus. Si ton environnement n'a pas accès au module `github.com/lib/pq`, exécute `go mod tidy` lorsque tu disposeras d'un accès réseau afin de récupérer le driver PostgreSQL.

## Stack Docker sandboxée
Pour isoler complètement l’ingest, la base et l’import, utilise `docker-compose.sandbox.yml`. Cette stack build une image légère contenant `ingest-server` et `importer`, déploie un PostgreSQL dédié et partage un volume `ingest-data` entre les services.

```bash
# Construire l'image et lancer postgres + l'ingest server
docker compose -f docker-compose.sandbox.yml up -d postgres ingest

# Configurer ton client pour pointer vers http://localhost:8081
# Puis, importer les données une fois (ou fixe un IMPORT_INTERVAL>0 pour boucler)
docker compose -f docker-compose.sandbox.yml run --rm \
  -e IMPORT_DSN="postgres://albion:albion@postgres:5432/albiondata?sslmode=disable" \
  importer
```

Variables utiles (définissables via `.env` ou `export VAR=value`) :

- `INGEST_PORT` – port exposé sur l’hôte (défaut 8081).
- `ALBION_PG_USER`, `ALBION_PG_PASSWORD`, `ALBION_PG_DB`, `ALBION_PG_PORT` – credentials PostgreSQL (défauts `albion` / `albion` / `albiondata` / `5433`).
- `IMPORT_INTERVAL` – si >0, l’importeur tourne en boucle toutes les X secondes pour synchroniser continuellement le volume `ingest-data` avec la base.

Grâce à cette sandbox, rien n’accède au système hôte hormis les ports mappés (`5433`, `8081`) et les volumes Docker, ce qui facilite les tests sans polluer ta machine.

# License
This project, and all contributed code, are licensed under the MIT
License. A copy of the MIT License may be found in the repository.
