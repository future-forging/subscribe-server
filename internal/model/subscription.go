package model

// SubscriptionCreateInput contains server-owned product metadata together with
// the email submitted by the public waiting page.
type SubscriptionCreateInput struct {
	ProductCode  string
	Email        string
	SourceOrigin string
	Website      string
}

// SubscriptionCreateOutput deliberately does not reveal whether a row was
// newly created or already existed.
type SubscriptionCreateOutput struct {
	Accepted bool
}
