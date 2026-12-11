# paramtag

## Why is this a thing?!
We wanted to experiment with AWS's Parameter Store as a centralized system for managing out configurations.  Turns out, it is a lot of work loading them and pushing the values into configuration structs to be used by other components.

Our solution was to use Go's awesome tag feature to ease the burden of using the SSM SDK directly.  This allows us to define our configuration in the struct itself and populate the struct's fields with values when loaded!

TLDR: Tags are awesome and injecting configuration from AWS into our structs with them is even awesomer!

## Install

`go get github.com/DanBrown95/paramtag`

## Getting started

It's as simple as defining a struct, decorating it with tags, and loading it. paramtag uses
[AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2) clients.

```Go
import (
    "github.com/DanBrown95/paramtag"
    awsconfig "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
    "github.com/aws/aws-sdk-go-v2/service/ssm"
)

type Config struct{
    Server   string `ssm:"/myapp/prod/server"`
    Port     int    `ssm:"/myapp/prod/port"`
    Password string `ssm:"/myapp/prod/password,decrypt"`
    APIKey   string `secretmanager:"myapp/prod/api-key"`
}

awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
if err != nil {
    return err
}

cfg := Config{}
err = paramtag.Load(ctx, ssm.NewFromConfig(awsCfg), secretsmanager.NewFromConfig(awsCfg), &cfg)
```

- `ssm:"name"` loads from Parameter Store; add `,decrypt` for a SecureString and `,json` to unmarshal JSON into the field.
- `secretmanager:"name"` loads a secret's string value from Secrets Manager.
- Either client may be `nil` when no field needs it.

## Runtime parameters

You can have a parameter defined at runtime by using the `LoadWithParameters` function:

``` go
type Config struct{
    Server   string `ssm:"/myapp/{{.env}}/server"`
    Port     int    `ssm:"/myapp/{{.env}}/port"`
    Password string `ssm:"/myapp/{{.env}}/password,decrypt"`
}

cfg := Config{}
err := paramtag.LoadWithParameters(ctx, ssm.NewFromConfig(awsCfg), nil, &cfg, paramtag.P{"env": "prod"})
```

Using `Server` as an example, this will be computed to a key of `/myapp/prod/server` at runtime.

## The Future

Here are some additional features we would like to see in the near future:

- Support type conversions for map type and slices of structs
- Allow tags defined on a parent struct to influence the child field tags
  - This is similar to how the xml package handles unmarshaling
