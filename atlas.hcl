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

variable "dev_database" {
  type    = string
  default = "atlas_dev_database_is_required"
}

env "local" {
  src = data.external_schema.gorm.url
  url = getenv("DATABASE_URL")
  dev = urlsetpath(getenv("DATABASE_URL"), var.dev_database)

  migration {
    dir              = "file://migrations"
    revisions_schema = "public"
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}

env "prod" {
  url = getenv("DATABASE_URL")

  migration {
    dir              = "file://migrations"
    revisions_schema = "public"
  }
}
