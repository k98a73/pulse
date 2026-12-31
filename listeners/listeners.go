package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(LogMonitorDown),
	laravel.Listen(LogMonitorRecovered),
	laravel.Listen(NotifySlackMonitorDown),
	laravel.Listen(NotifySlackMonitorRecovered),
	laravel.Listen(NotifySlackSSLExpiringSoon),
	laravel.Listen(NotifySlackSSLCheckFailed),
	laravel.Listen(NotifySlackSSLCheckRecovered),
}
