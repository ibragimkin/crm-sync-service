package dto

// ContactsResponse - DTO для ответа от .../api/v4/contacts
type ContactsResponse struct {
	Page     int `json:"_page"`
	Embedded struct {
		Contacts []AmoContact `json:"contacts"`
	} `json:"_embedded"`
}

type AmoContact struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	CustomFields []CustomField `json:"custom_fields_values"`
}

type CustomField struct {
	FieldID   int64        `json:"field_id"`
	FieldName string       `json:"field_name"`
	FieldCode string       `json:"field_code"`
	Values    []FieldValue `json:"values"`
}

type FieldValue struct {
	Value    string `json:"value"`
	EnumID   int64  `json:"enum_id"`
	EnumCode string `json:"enum_code"`
}
