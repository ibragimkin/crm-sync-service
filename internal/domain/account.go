package domain

type Account struct {
	ID           string `json:"id"`            // id аккаунта
	AccessToken  string `json:"access_token"`  // Токен доступа
	RefreshToken string `json:"refresh_token"` // Токен обновления
	Expires      int64  `json:"expires"`       // Дата просрочки токена доступа
}
