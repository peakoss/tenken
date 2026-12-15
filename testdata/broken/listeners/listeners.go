package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(RefreshPost),
	laravel.ListenAtDispatch(ClearCache),
}
