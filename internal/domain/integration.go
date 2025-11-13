package domain

type Integration struct {
	ID          string `json:"id"`           // id интеграции
	AccountID   string `json:"account_id"`   // id аккаунта
	SecretKey   string `json:"secret_key"`   // Секретный ключ
	ClientID    string `json:"client_id"`    // Идентификатор клиента
	RedirectURL string `json:"redirect_url"` // Адрес перенаправления
	AuthCode    string `json:"auth_code"`    // Код авторизаци
}
