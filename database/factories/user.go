// Package factories defines model factories for tests and seeding.
package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User defines the factory for User models.
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

// Unverified clears the email verification timestamp on a generated User.
func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
