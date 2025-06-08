# yapp

yapp is a clone of an unspecific social media, that's it.

- Built with HTMX and Alpine.js on the frontend.
- Bob as the "ORM".
- Gomponents as the templating engine.
- The standard net/http (albeit i built custom handlers on the top of it) as the "web framework".

# Building

Copy the `example.config.toml` to `config.toml`, and change the options, or not, the defaults would be enough for testing.

Then just `go run ./cmd/server`, or `go tool air` for live reloading.

# Features

- User auth. (probably should use refresh tokens)
- Posting with markdown content, and the ability to edit them and set visibility.
- Reactions and replies to posts.
- User profiles.
- Ability to upload images. (videos are difficult to process)
- Follow other users or send friend requests, or block them.
- Chatting with others.
- Communities with role and permission based system.
- Group chats.
- Searching for posts and users.
