variable "envfile" {
  type    = string
  default = "../.env"
}

locals {
  envfile = {
    for line in split("\n", file(var.envfile)): split("=", line)[0] => regex("=(.*)", line)[0]
    if !startswith(line, "#") && length(split("=", line)) > 1
  }
}

env "test" {
  url = "mysql://${local.envfile["TEST_MYSQL_USER"]}:${local.envfile["TEST_MYSQL_PASSWORD"]}@127.0.0.1:${local.envfile["TEST_MYSQL_PORT"]}/${local.envfile["TEST_MYSQL_DATABASE"]}"
  migration {
    dir = "file://migrations/test"
  }
}

env "local" {
  url = "mysql://${local.envfile["MYSQL_USER"]}:${local.envfile["MYSQL_PASSWORD"]}@127.0.0.1:${local.envfile["DB_PORT"]}/${local.envfile["MYSQL_DATABASE"]}"
  migration {
    dir = "file://migrations/core"
  }
}
