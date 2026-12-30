{
  outputs = { ... }: {
    platformd = {
    version = 1;
    apps = {
      web = {
        kind = "web";
        image = "ghcr.io/elskow/codepair-web:demo";
        health = "http";
        health_path = "/healthz";
        links = [ "core" "peer" ];
      };

      core = {
        kind = "service";
        image = "ghcr.io/elskow/codepair-server:demo";
        port = 9000;
        health = "tcp";
        health_path = "/health";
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
          "DEMO_MODE"
        ];
      };

      peer = {
        kind = "service";
        image = "ghcr.io/elskow/codepair-server:demo";
        port = 9001;
        health = "tcp";
        health_path = "/health";
        links = [ "core" ];
        secrets = true;
        env = [
          "ROLE"
          "CORE_BASE_URL"
          "DEMO_MODE"
          "TURN_KEY_ID"
          "TURN_KEY_API_TOKEN"
        ];
      };

      db = {
        kind = "service";
        image = "docker.io/library/postgres:16-alpine";
        port = 5432;
        health = "tcp";
        secrets = true;
        env = [
          "POSTGRES_USER"
          "POSTGRES_PASSWORD"
          "POSTGRES_DB"
          "PGDATA"
        ];
      };
    };
    };
  };
}
