# Requirements
- Postgres
- Go toolchain (1.26.5)

# Installation
After installing the Go toolchain, run `go install github.com/mythenox/gator`

# Usage
The program requires the config file ~/.gatorconfig.json.
The JSON file should have two entries: `db_url` whose value is
the connection string for your Postgres database,
and `current_user_name` whose value is either your preferred username or an empty string.

# Commands
- gator login <name>
    - logs in as a registered user.
- gator register <name>
    - registers the given user.
- gator reset
    - unregisters all users, and deletes all feeds and posts.
- gator users
    - lists all registered users
- gator addfeed <name> <url>
    - adds specified RSS feed to database, and sets the currently logged in user as a follower.
- gator follow <url>
    - sets the current user as a follower of the RSS feed specified by the provided URL if it exists in the database.
- gator unfollow <url>
    - removes the current user as a follower of the RSS feed specified by the provided URL if it exists in the database.
- gator following
    - lists all RSS feeds the current user is following.
- gator agg <frequency>
    - aggregates posts from the RSS feeds the current user is following,
    with an update frequency of <frequency> (i.e. 5s, 1m, 1h).
- gator browse [optional: <limit>]
    - lists the title, URL, and description of <limit> aggregated posts
    from the followed RSS feeds. If no limit is provided, it defaults to 2.