package domain

type Account struct {
	ID             string `json:"id"`              // id аккаунта
	Subdomain      string `json:"subdomain"`       // Субомен аккаунта.
	AccessToken    string `json:"access_token"`    // Токен доступа
	RefreshToken   string `json:"refresh_token"`   // Токен обновления
	Expires        int64  `json:"expires"`         // Дата просрочки токена доступа
	UnisenderKey   string `json:"unisender_key"`   // Токен unisender
	IsUnsubscribed bool   `json:"is_unsubscribed"` // Статус подписки пользователя.
	Synced         bool   `json:"synced"`
}

type TokenData struct {
	ID           string `json:"id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Expires      int64  `json:"expires"`
}
