package commands

import (
	"context"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// CreateTeam issues a new tenant team.
type CreateTeam struct {
	slug string
}

func (*CreateTeam) Name() string        { return "team:create" }
func (*CreateTeam) Description() string { return "Create a team" }

func (t *CreateTeam) Flags(flags *flag.FlagSet) {
	flags.StringVar(&t.slug, "slug", "", "The team's `slug` (defaults to a slugified name)")
}

func (*CreateTeam) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "name", Description: "The team's name", Required: true},
	}
}

func (t *CreateTeam) Run(ctx context.Context, c *console.Console) error {
	name := c.Args[0]
	slug := t.slug
	if slug == "" {
		slug = str.Slug(name)
	}
	if slug == "" {
		return console.Usagef("the team name does not produce a slug; provide --slug")
	}

	team := models.Team{Name: name, Slug: slug}
	if err := model.Create(ctx, &team); err != nil {
		return err
	}

	c.Successf("Created team %q with slug %q.", team.Name, team.Slug)

	return nil
}
