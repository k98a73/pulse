package notificationchannels

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type ChannelForm struct {
	Type   string `json:"type"`
	Target string `json:"target"`
}

func (f *ChannelForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.NotificationChannelTypeSlack)),
		rule.Field(&f.Target, rule.Required, rule.Max(models.MaxTargetLength), rule.URL, rules.SlackWebhookURL{}),
	)
}

func Index(r *web.Request) *web.Response {
	channels, err := model.Query[models.NotificationChannel]().
		WhereEq("team_id", models.CurrentUser(r).TeamID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("NotificationChannels/Index", inertia.Props{"channels": channels})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ChannelForm]()
	if err != nil {
		return web.Fail(err)
	}

	channel := models.NotificationChannel{
		TeamID: models.CurrentUser(r).TeamID,
		Type:   form.Type,
		Target: form.Target,
	}
	if err := model.Create(r, &channel); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("notification-channels.index")
}

func Destroy(r *web.Request) *web.Response {
	channel, err := teamChannel(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &channel); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("notification-channels.index")
}

func teamChannel(r *web.Request) (models.NotificationChannel, error) {
	channel, err := model.FromRoute[models.NotificationChannel](r, "channel")
	if err != nil {
		return channel, err
	}

	if channel.TeamID != models.CurrentUser(r).TeamID {
		return channel, &web.Error{Status: http.StatusNotFound}
	}

	return channel, nil
}
