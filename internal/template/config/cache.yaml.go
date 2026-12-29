package config_template

const RedisYamlConfigTemplate string = `
redis:
  address: "localhost"
  port: "6379"
  client_name: "your_service/app_name"
  password: "password"
`

const ValkeyYamlConfigTemplate string = `
valkey:
  address: "localhost"
  port: "6379"
  username: "username"
  password: "password"
`

const DragonFlyYamlConfigTemplate string = `
dragonfly:
  address: "localhost"
  port: "6379"
  client_name: "your_service/app_name"
  password: "password"
`

const RedictYamlConfigTemplate string = `
redict:
  address: "localhost"
  port: "6379"
  client_name: "your_service/app_name"
  password: "password"
`
