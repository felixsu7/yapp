package handler

const (
	RouteIndex      = RouteHome
	RoutePublicDir  = "/public/"
	RouteOldFavicon = "/favicon.ico"
	RouteNewFavicon = RoutePublicDir + "favicon.ico"

	RouteHome     = "/home"
	RouteRegister = "/register"
	RouteLogin    = "/login"
	RouteLogout   = "/logout"

	RoutePost     = "/post"
	RouteViewPost = "/post/{id}"
	RouteNewPost  = "/newpost"
	RoutePostList = "/postlist"
)
