{
  outputs = { ... }: {
    platformd = {
    version = 1;
    apps = {
      web = {
        kind = "web";
        profile = "generic";
        image = "ghcr.io/elskow/codepair-web:main";
        health = "http";
        health_path = "/healthz";
        mem = "128MiB";
        idle_timeout = "5m";
        links = [ "core" "peer" ];
      };

      core = {
        kind = "service";
        profile = "go";
        image = "ghcr.io/elskow/codepair-server:main";
        port = 9000;
        health = "tcp";
        health_path = "/health";
        mem = "128MiB";
        links = [ "db" ];
        secrets = true;
        env = [
          "ROLE"
          "DATABASE_USER"
          "DATABASE_PASSWORD"
          "DATABASE_DBNAME"
          "JWT_SECRET"
          "JWT_REFRESH_SECRET"
          "BOOTSTRAP_ADMIN_EMAIL"
          "BOOTSTRAP_ADMIN_PASSWORD"
        ];
      };

      peer = {
        kind = "service";
        profile = "go";
        image = "ghcr.io/elskow/codepair-server:main";
        port = 9001;
        health = "tcp";
        health_path = "/health";
        mem = "128MiB";
        links = [ "core" ];
        secrets = true;
        env = [
          "ROLE"
          "CORE_BASE_URL"
          "TURN_KEY_ID"
          "TURN_KEY_API_TOKEN"
        ];
      };

      db = {
        kind = "service";
        profile = "generic";
        image = "docker.io/library/postgres:16-alpine";
        port = 5432;
        health = "tcp";
        mem = "256MiB";
        volumes = [
          {
            name = "codepair-pgdata";
            path = "/var/lib/postgresql/data";
          }
        ];
        backup = {
          hour = 3;
          keep = 7;
        };
        secrets = true;
        env = [
          "POSTGRES_USER"
          "POSTGRES_PASSWORD"
          "POSTGRES_DB"
        ];
      };
    };
    };
  };
}
