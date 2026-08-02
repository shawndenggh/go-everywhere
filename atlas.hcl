data "external_schema" "gorm" {
  program = [
    "go",
    "tool",
    "atlas-provider-gorm",
    "load",
    "--path", "./internal/user",
    "--models", "User,Session",
    "--dialect", "postgres",
  ]
}

env "gorm" {
  src = data.external_schema.gorm.url
  url = getenv("DATABASE_URL")
  dev = urlsetpath(getenv("DATABASE_URL"), "go_everywhere_dev")

  migration {
    dir = "file://migrations"
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
