package posts

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// StorePost gives its title a maximum alone, and its body a minimum alone, as
// rule.Required is the minimum of a string.
type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255).Message("The title is too long.")),
		rule.Field(&f.Body, rule.Required),
	)
}

// UpdatePost gives its title no rules, a string the request may leave out.
type UpdatePost struct {
	Title validation.Sometimes[string] `json:"title"`
	Body  validation.Sometimes[string] `json:"body"`
}

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title),
		rule.Field(&f.Body, rule.Required, rule.Max(10_000)),
	)
}

// ListPosts limits its fields in every way the rules accept, but its page
// has no maximum and its status is limited only sometimes.
type ListPosts struct {
	Page    int
	PerPage *int
	Price   float64
	Sort    string
	ID      string
	Status  string
	Draft   bool
}

func (f *ListPosts) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.PerPage, rule.Between(1, 100)),
		rule.Field(&f.Price, rule.Message(rule.Min(0), "A price is never negative."), rule.Max(10_000)),
		rule.Field(&f.Sort, rule.In("title", "published_at")),
		rule.Field(&f.ID, rule.UUID),
		rule.Field(&f.Status, rule.When(f.Draft, rule.Between(1, 20))),
		rule.Field(&f.Draft, rule.Boolean),
	)
}

// filters binds its rules inline, in place of a Rules method, and gives its
// page size a minimum alone.
func filters(r *web.Request) (ListPosts, error) {
	filters := ListPosts{Page: 1}
	err := r.QueryInto(&filters, rule.Field(&filters.PerPage, rule.Min(1)))

	return filters, err
}

// TagPost leaves lists and their items without a maximum, and one field
// without any rule. Its labels and slugs have every limit.
type TagPost struct {
	Tags   []string          `json:"tags"`
	Scores []int             `json:"scores"`
	Labels map[string]string `json:"labels"`
	Slugs  []string          `json:"slugs"`
	Note   string            `json:"note"`
	Views  uint              `json:"views"`
	Token  string            `json:"-"`
}

func (f *TagPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tags, rule.Max(10)),
		rule.Field(&f.Scores, rule.Each(rule.Min(0))),
		rule.Field(&f.Labels, rule.AllowedKeys("color"), rule.Each(rule.Max(20))),
		rule.Field(&f.Slugs, rule.Between(1, 5), rule.Each(rule.Required, rule.Max(50)).Label("slug")),
		rule.Field(&f.Views, rule.Max(1_000)),
	)
}

// RegisterUser limits its password below alone. Its other passwords have a
// maximum, from the method of the rule or from hash.Password.
type RegisterUser struct {
	Password string  `json:"password"`
	Backup   string  `json:"backup"`
	PIN      string  `json:"pin"`
	Bio      *string `json:"bio"`
}

func (f *RegisterUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Password),
		rule.Field(&f.Backup, rule.Password.Min(12).Max(72)),
		rule.Field(&f.PIN, rule.Required, hash.Password),
		rule.Field(&f.Bio, rule.Max(500)),
	)
}

// SearchPosts spreads its fields into validation.For, which can't be read, so
// the field without a rule is left alone.
type SearchPosts struct {
	Query string `json:"query"`
	Scope string `json:"scope"`
}

func (f *SearchPosts) Rules() validation.Rules {
	fields := []validation.FieldRules{rule.Field(&f.Query, rule.Required, rule.Max(100))}

	return validation.For(f, fields...)
}
