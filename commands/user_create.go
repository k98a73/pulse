package commands

import (
	"context"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateUser invites a user into a team.
type CreateUser struct {
	team string
}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user" }

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.team, "team", "", "The `slug` of the team the user joins (required)")
}

func (*CreateUser) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "name", Description: "The user's name", Required: true},
		{Name: "email", Description: "The user's email address", Required: true},
		{Name: "password", Description: "The user's password (prompted if omitted)", Required: false},
	}
}

func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	if u.team == "" {
		return console.Usagef("the --team option is required")
	}

	team, err := model.Query[models.Team]().WhereEq("slug", u.team).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			c.Errorf("No team found with slug %q.", u.team)

			return console.Exit(1)
		}

		return err
	}

	password := ""
	if len(c.Args) > 2 {
		password = c.Args[2]
	} else {
		password, err = c.Secret(ctx, "Password", console.Required())
		if err != nil {
			return err
		}
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user := models.User{
		TeamID:   team.ID,
		Name:     c.Args[0],
		Email:    c.Args[1],
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		if db.IsUniqueViolation(err) {
			c.Errorf("A user with email %q already exists.", user.Email)

			return console.Exit(1)
		}

		return err
	}

	c.Successf("Created user %q in team %q.", user.Email, team.Slug)

	return nil
}
