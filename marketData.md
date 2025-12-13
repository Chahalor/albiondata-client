- markethistory => l historique (le graphe avec les vente par 27h/7j/30j)
- marketorders:
	- si AuctionType == request => buy order
	- si AuctionType == offer   => sell order

```json
{
  "Orders": [
    {
      "Id": 2359655345,							// id de l'ordre de vente
      "ItemTypeId": "T6_SHOES_CLOTH_SET3",		// id de l item
      "ItemGroupTypeId": "T6_SHOES_CLOTH_SET3",	// id du groupe d item
      "LocationId": "1301",						// la map
      "QualityLevel": 1,						// qualiter de l item
      "EnchantmentLevel": 0,					// le .1, .2, .3, .4
      "UnitPriceSilver": 80290000,				// Tout les bit du float pour le prix (la le vrais prix c'est 8029 silver)
      "Amount": 93,								// quantiter en vente
      "AuctionType": "request",					// le type d ordre
      "Expires": "2026-01-11T13:34:09.015984"	// le timestamp d'expiration de l ordre
    },
	...
  ]
}