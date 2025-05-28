# yapp

yapp is a clone of an unspecific social media, that's it.

# Building

Copy the `example.config.yaml` to `config.yaml` and change the options, or not, the defaults would be enough for testing.

Then just `go run cmd/server/main.go`, or `go tool air` for live reloading.

# Architecture

* `cmd/server/`: The main entrypoint of yapp.
* `component/`: UI Components using Gomponents.
* `component/layout/`: Containers of components which can be rendered as a full page.
* `component/model/`: Essentially "Props" to avoid many parameters in components.
* `config/`: Configuration loading, see `example.config.yaml`.
* `ent/`: Ent schemas.
* `handler/`: Route handlers, note that the handlers are Custom.
* `logger/`: Uses tint for pretty logs, can output to stdout with color, to files, or as JSON in `.json` files.
* `middleware/`: Middlewares.
* `public/`: JS, CSS, etc.
* `router/`: Routers, where routes and middlewares are mounted.
* `server/`: Essentially a container of many structs.
* `storage/`: Stores the database client, session managers, cache, auth stuff, etc. Passed to handlers.
* `error.go`: Custom Errors.
