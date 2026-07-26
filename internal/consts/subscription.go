package consts

const (
	SubscriptionStatusSubscribed = "subscribed"
	SubscriptionStatusExported   = "exported"

	ContextKeySubscriptionProductCode  = "subscription.product_code"
	ContextKeySubscriptionSourceOrigin = "subscription.source_origin"
)

// SubscriptionSite is a server-owned mapping between a public waiting page and
// the product whose updates the visitor is subscribing to.
type SubscriptionSite struct {
	ProductCode string
	Origin      string
}

var subscriptionSites = map[string]SubscriptionSite{
	"https://acro.dreamflow.cn": {
		ProductCode: "acro",
		Origin:      "https://acro.dreamflow.cn",
	},
	"https://dreamflow.cn": {
		ProductCode: "dreamflow",
		Origin:      "https://dreamflow.cn",
	},
}

// ResolveSubscriptionSite requires an exact scheme-and-host match. It
// intentionally does not accept wildcard subdomains.
func ResolveSubscriptionSite(origin string) (SubscriptionSite, bool) {
	site, ok := subscriptionSites[origin]
	return site, ok
}
