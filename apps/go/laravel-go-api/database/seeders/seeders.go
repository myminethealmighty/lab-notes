package seeders

import (
	"context"
	"os"
	"strconv"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	count := 1000
	if raw := os.Getenv("SEED_CUSTOMERS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			count = n
		}
	}

	for i := 1; i <= count; i++ {
		if _, err := factories.Customer.Create(ctx, factories.CustomerNumbered(i)); err != nil {
			return err
		}
	}

	return nil
}
