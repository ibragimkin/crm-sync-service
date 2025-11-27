package amocrm

import (
	"strconv"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

// mapAmoToDomainContact парсит контакты из ответа api/v4/contacts в массив контактов domain.Contact.
func mapAmoToDomainContact(response *ContactsResponse) []domain.Contact {
	amoContacts := response.Embedded.Contacts
	contacts := make([]domain.Contact, 0, len(amoContacts))
	for _, amoContact := range amoContacts {
		email := ""
		for _, field := range amoContact.CustomFields {
			if field.FieldCode == "EMAIL" {
				if len(field.Values) > 0 {
					email = field.Values[0].Value
					break
				}
			}
		}
		if amoContact.Name != "" && email != "" {
			contacts = append(contacts, domain.Contact{
				ID:        strconv.Itoa(int(amoContact.ID)),
				AccountId: response.Embedded.AccountID,
				Name:      amoContact.Name,
				Email:     email,
				Synced:    false,
			})
		}

	}
	return contacts
}
