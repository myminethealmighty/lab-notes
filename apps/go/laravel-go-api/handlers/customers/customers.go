package customers

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type IndexQuery struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

type SearchQuery struct {
	Q       string `json:"q"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

func (q *SearchQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Q, rule.Required, rule.Max(255)),
	)
}

type StoreCustomer struct {
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	Phone   *string `json:"phone"`
	Company *string `json:"company"`
	City    *string `json:"city"`
	Country *string `json:"country"`
	Status  string  `json:"status"`
	Notes   *string `json:"notes"`
}

func (f *StoreCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.Customer]()),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Company, rule.Max(255)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Country, rule.Max(100)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "inactive")),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

type UpdateCustomer struct {
	customer *models.Customer
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Phone    *string `json:"phone"`
	Company  *string `json:"company"`
	City     *string `json:"city"`
	Country  *string `json:"country"`
	Status   string  `json:"status"`
	Notes    *string `json:"notes"`
}

func (f *UpdateCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.Customer]().Ignore(f.customer)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Company, rule.Max(255)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Country, rule.Max(100)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "inactive")),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[IndexQuery]()
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Query[models.Customer]().
		OrderBy("id").
		Paginate(r, r.Page(perPage(query.PerPage)))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(customers.WithQueryString())
}

func Search(r *web.Request) *web.Response {
	query, err := r.Query[SearchQuery]()
	if err != nil {
		return web.Fail(err)
	}

	pattern := "%" + query.Q + "%"
	customers, err := model.Query[models.Customer]().
		WhereGroup(func(q *model.Builder[models.Customer]) *model.Builder[models.Customer] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("company", pattern, false).
				OrWhereLike("city", pattern, false)
		}).
		OrderBy("id").
		Paginate(r, r.Page(perPage(query.PerPage)))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(customers.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(customer)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	customer := models.Customer{
		Name:    form.Name,
		Email:   form.Email,
		Phone:   form.Phone,
		Company: form.Company,
		City:    form.City,
		Country: form.Country,
		Status:  form.Status,
		Notes:   form.Notes,
	}
	if err := model.Create(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.Created(customer)
}

func Update(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateCustomer{customer: &customer}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	customer.Name = form.Name
	customer.Email = form.Email
	customer.Phone = form.Phone
	customer.Company = form.Company
	customer.City = form.City
	customer.Country = form.Country
	customer.Status = form.Status
	customer.Notes = form.Notes
	if err := model.Save(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.JSON(customer)
}

func Destroy(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"deleted": true})
}

func perPage(n int) int {
	if n <= 0 {
		return 15
	}
	if n > 100 {
		return 100
	}
	return n
}
