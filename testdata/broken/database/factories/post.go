package factories

import (
	"math/rand/v2"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Post draws its date from math/rand, which a factory may.
var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title:       fake.Sentence(),
		Body:        fake.Paragraph(),
		PublishedAt: new(fake.Now().Add(-time.Duration(rand.IntN(30)) * 24 * time.Hour)),
	}
})
