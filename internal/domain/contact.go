package domain

type Contact struct {
	ContactId string `json:"contact_id"`
	AccountId string `json:"account_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Deleted   bool   `json:"deleted"`
	Synced    bool   `json:"synced"`
}
