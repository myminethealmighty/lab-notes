package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Customer = factory.New(func(fake *factory.Faker) models.Customer {
	phone := fake.PhoneNumber()
	company := fake.Company()
	city := fake.City()
	country := fake.Country()
	notes := fake.Sentence()
	status := "active"
	if fake.Boolean(20) {
		status = "inactive"
	}

	return models.Customer{
		Name:    fake.Name(),
		Email:   fake.Unique().Email(),
		Phone:   &phone,
		Company: &company,
		City:    &city,
		Country: &country,
		Status:  status,
		Notes:   &notes,
	}
})

func CustomerNumbered(n int) func(*models.Customer) {
	return func(customer *models.Customer) {
		customer.Name = fmt.Sprintf("Customer %d", n)
		customer.Email = fmt.Sprintf("customer%d@example.test", n)
		if n%5 == 0 {
			customer.Status = "inactive"
		} else {
			customer.Status = "active"
		}
	}
}
