package amocrm

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/amocrm/dto"
)

// mapAmoToDomainContact парсит контакты из ответа api/v4/contacts в массив контактов domain.Contact.
func mapAmoToDomainContact(response *dto.ContactsResponse) []domain.Contact {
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
				Name:  amoContact.Name,
				Email: email,
			})
		}

	}
	return contacts
}
