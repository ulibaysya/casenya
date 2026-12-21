## PostgreSQL

Requirements for running integration tests that depend on PostgreSQL:

- Service database that tests connect to in order to manage test databases
- User with permission to create, drop databases, connect to newly created databases

Specify the connection string for these requirements in the `TEST_PG_CONNSTR` environment variable.

- Clean database with only migrations applied. It is used as template for test databases

Specify its name in the `TEST_PG_TEMPLATE_DB` environment variable.

You can use the Docker Compose in the postgres directory to set up a suitable environment.
