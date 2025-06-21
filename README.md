# yapp

A bulletin board with messaging features.

- HTMX and Alpine.js on the frontend.
- Supports multiple data stores, currently in-memory and Sqlite3 data store is implemented.
- Gomponents as the templating engine.
- The standard net/http as the "web framework".

# Building

Copy the `example.config.toml` to `config.toml`, and change the options, or not, the defaults would be enough for testing.

Then just `go run ./cmd/server`, or `go tool air` or `make` for live reloading.

# Credits

- [Original Icon](https://www.svgrepo.com/svg/449604/bulletin-board) (used the site's editor for customization)
- [Favicon Converter](https://favicon.io/favicon-converter)
