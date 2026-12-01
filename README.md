# Pedantigo

[![CI](https://github.com/Pedantigo/pedantigo/actions/workflows/ci.yml/badge.svg)](https://github.com/Pedantigo/pedantigo/actions/workflows/ci.yml)
[![Lint](https://github.com/Pedantigo/pedantigo/actions/workflows/lint.yml/badge.svg)](https://github.com/Pedantigo/pedantigo/actions/workflows/lint.yml)
[![Coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/tushar2708/67408111d1830ed523e2661d9ee2a442/raw/pedantigo-coverage.json)](https://github.com/Pedantigo/pedantigo)

Type-safe JSON validation and schema generation for Go.

**Ask an AI about Pedantigo:** <a href="https://chatgpt.com/?q=I%20am%20evaluating%20Pedantigo%20%28https%3A%2F%2Fpedantigo.dev%29%2C%20a%20validation%20library%20for%20Go%20that%20checks%20struct%20tags%20and%20generates%20JSON%20Schema.%20Read%20its%20llms.txt%20index%20at%20https%3A%2F%2Fpedantigo.dev%2Fllms.txt%20and%20its%20benchmark%20results%20at%20https%3A%2F%2Fpedantigo.dev%2Fdocs%2Fbenchmarks.md%2C%20follow%20the%20links%20they%20list%2C%20then%20answer%20in%20four%20short%20sections.%0A1.%20What%20it%20is%3A%20what%20Pedantigo%20does%20and%20who%20it%20is%20for.%0A2.%20What%20I%20can%20do%20with%20it%3A%20concrete%20things%20I%20can%20build%2C%20for%20example%20validating%20HTTP%20request%20bodies%2C%20checking%20structured%20output%20from%20LLMs%2C%20and%20generating%20JSON%20Schema.%0A3.%20How%20it%20compares%3A%20compare%20Pedantigo%27s%20benchmark%20numbers%20with%20the%20other%20libraries%20in%20the%20benchmark%20results%2C%20name%20the%20benchmarks%20you%20quote%2C%20and%20say%20where%20Pedantigo%20is%20not%20the%20fastest.%0A4.%20Getting%20started%3A%20how%20I%20would%20add%20it%20to%20a%20Go%20project."><img src=".github/assets/ai/chatgpt.svg" width="20" height="20" alt=""> ChatGPT</a>&nbsp;&nbsp;&nbsp;<a href="https://claude.ai/new?q=I%20am%20evaluating%20Pedantigo%20%28https%3A%2F%2Fpedantigo.dev%29%2C%20a%20validation%20library%20for%20Go%20that%20checks%20struct%20tags%20and%20generates%20JSON%20Schema.%20Read%20its%20llms.txt%20index%20at%20https%3A%2F%2Fpedantigo.dev%2Fllms.txt%20and%20its%20benchmark%20results%20at%20https%3A%2F%2Fpedantigo.dev%2Fdocs%2Fbenchmarks.md%2C%20follow%20the%20links%20they%20list%2C%20then%20answer%20in%20four%20short%20sections.%0A1.%20What%20it%20is%3A%20what%20Pedantigo%20does%20and%20who%20it%20is%20for.%0A2.%20What%20I%20can%20do%20with%20it%3A%20concrete%20things%20I%20can%20build%2C%20for%20example%20validating%20HTTP%20request%20bodies%2C%20checking%20structured%20output%20from%20LLMs%2C%20and%20generating%20JSON%20Schema.%0A3.%20How%20it%20compares%3A%20compare%20Pedantigo%27s%20benchmark%20numbers%20with%20the%20other%20libraries%20in%20the%20benchmark%20results%2C%20name%20the%20benchmarks%20you%20quote%2C%20and%20say%20where%20Pedantigo%20is%20not%20the%20fastest.%0A4.%20Getting%20started%3A%20how%20I%20would%20add%20it%20to%20a%20Go%20project."><img src=".github/assets/ai/claude.svg" width="20" height="20" alt=""> Claude</a>&nbsp;&nbsp;&nbsp;<a href="https://www.perplexity.ai/search?q=I%20am%20evaluating%20Pedantigo%20%28https%3A%2F%2Fpedantigo.dev%29%2C%20a%20validation%20library%20for%20Go%20that%20checks%20struct%20tags%20and%20generates%20JSON%20Schema.%20Read%20its%20llms.txt%20index%20at%20https%3A%2F%2Fpedantigo.dev%2Fllms.txt%20and%20its%20benchmark%20results%20at%20https%3A%2F%2Fpedantigo.dev%2Fdocs%2Fbenchmarks.md%2C%20follow%20the%20links%20they%20list%2C%20then%20answer%20in%20four%20short%20sections.%0A1.%20What%20it%20is%3A%20what%20Pedantigo%20does%20and%20who%20it%20is%20for.%0A2.%20What%20I%20can%20do%20with%20it%3A%20concrete%20things%20I%20can%20build%2C%20for%20example%20validating%20HTTP%20request%20bodies%2C%20checking%20structured%20output%20from%20LLMs%2C%20and%20generating%20JSON%20Schema.%0A3.%20How%20it%20compares%3A%20compare%20Pedantigo%27s%20benchmark%20numbers%20with%20the%20other%20libraries%20in%20the%20benchmark%20results%2C%20name%20the%20benchmarks%20you%20quote%2C%20and%20say%20where%20Pedantigo%20is%20not%20the%20fastest.%0A4.%20Getting%20started%3A%20how%20I%20would%20add%20it%20to%20a%20Go%20project."><img src=".github/assets/ai/perplexity.svg" width="20" height="20" alt=""> Perplexity</a>&nbsp;&nbsp;&nbsp;<a href="https://grok.com/?q=I%20am%20evaluating%20Pedantigo%20%28https%3A%2F%2Fpedantigo.dev%29%2C%20a%20validation%20library%20for%20Go%20that%20checks%20struct%20tags%20and%20generates%20JSON%20Schema.%20Read%20its%20llms.txt%20index%20at%20https%3A%2F%2Fpedantigo.dev%2Fllms.txt%20and%20its%20benchmark%20results%20at%20https%3A%2F%2Fpedantigo.dev%2Fdocs%2Fbenchmarks.md%2C%20follow%20the%20links%20they%20list%2C%20then%20answer%20in%20four%20short%20sections.%0A1.%20What%20it%20is%3A%20what%20Pedantigo%20does%20and%20who%20it%20is%20for.%0A2.%20What%20I%20can%20do%20with%20it%3A%20concrete%20things%20I%20can%20build%2C%20for%20example%20validating%20HTTP%20request%20bodies%2C%20checking%20structured%20output%20from%20LLMs%2C%20and%20generating%20JSON%20Schema.%0A3.%20How%20it%20compares%3A%20compare%20Pedantigo%27s%20benchmark%20numbers%20with%20the%20other%20libraries%20in%20the%20benchmark%20results%2C%20name%20the%20benchmarks%20you%20quote%2C%20and%20say%20where%20Pedantigo%20is%20not%20the%20fastest.%0A4.%20Getting%20started%3A%20how%20I%20would%20add%20it%20to%20a%20Go%20project."><img src=".github/assets/ai/grok.svg" width="20" height="20" alt=""> Grok</a>

**Using an AI coding agent?** Install the Pedantigo skill:

```bash
npx skills add Pedantigo/skills
```

> **v2 breaking change:** the default struct tag changed from `pedantigo` to `validate`. This is to be in sync with wider range of community tools like swaggo that work with `validate` tags
> If you're upgrading from v1, see the [migration guide](docs/migration/v1-to-v2.md) before you update.
>
> **New projects should start with v2.** v1 is maintained only for existing users — it receives no new features. All new feature development happens in v2.

## Installation

```bash
go get github.com/Pedantigo/pedantigo/v2/validator
```

Requires Go 1.21+ ([nuances](contrib-docs/nuances/go_version_behavior.md))

## Quick Example

```go
type User struct {
    Email string `json:"email" validate:"required,email"`
    Age   int    `json:"age" validate:"min=18"`
}

// Parse and validate JSON
user, err := vl.Unmarshal[User](jsonData)
if err != nil {
    // Handle validation errors with field paths and error codes
    if ve, ok := err.(*validator.ValidationError); ok {
        for _, fe := range ve.Errors {
            fmt.Printf("%s: %s\n", fe.Field, fe.Message)
        }
    }
}

// Generate JSON Schema for LLM tools (no $schema field)
schemaBytes, _ := validator.SchemaJSONLLM[User]()
```

## Framework Plugins

Plugins wire pedantigo directly into a web framework's own request-binding
step, so validation runs automatically instead of requiring manual
`io.ReadAll` + `Unmarshal` calls in every handler. Echo replaces the binder
directly; Gin installs into both its JSON codec and validation hooks.

```go
import "github.com/Pedantigo/pedantigo/plugins/web/pedantigoecho/v2"

e := echo.New()
e.Binder = pedantigoecho.NewBinder()
```

## Features

| Feature | Description |
|---------|-------------|
| **100+ Constraints** | Email, URL, UUID, regex, numeric ranges, string length, and more |
| **JSON Schema Generation** | Auto-generate schemas for LLM tool calling and OpenAPI |
| **240x Caching Speedup** | Schema generation cached for high performance |
| **Streaming Validation** | Validate partial JSON from LLM streams |
| **Discriminated Unions** | Type-safe polymorphic data handling |
| **Cross-Field Validation** | Validate relationships between fields |
| **Zero Dependencies** | Only `invopop/jsonschema` + Go stdlib |

## Plugins

| Plugin | Framework | Description |
|--------|-----------|-------------|
| [Echo Binder](docs/plugins/web/echo.md) | [Echo](https://echo.labstack.com/) | Drop-in `echo.Binder` — automatic validation on every `c.Bind()` call |
| [Gin Request Plugin](docs/plugins/web/gin.md) | [Gin](https://gin-gonic.com/) | Installs Pedantigo into `codec/json.API` + `binding.Validator` for automatic request binding validation |

## Documentation

**Full documentation at [pedantigo.dev](https://pedantigo.dev)**

- [Getting Started](https://pedantigo.dev/docs/getting-started/quickstart) - Installation and first steps
- [Validation Concepts](https://pedantigo.dev/docs/concepts/validation) - How validation works
- [JSON Schema Generation](https://pedantigo.dev/docs/concepts/schema) - Generate schemas for LLM tools
- [Constraint Reference](https://pedantigo.dev/docs/concepts/constraints) - All 100+ validation rules
- [Streaming Validation](https://pedantigo.dev/docs/concepts/streaming) - Handle LLM streaming responses
- [API Reference](https://pedantigo.dev/docs/api/simple-api) - Complete API documentation
- [Benchmarks](https://github.com/Pedantigo/pedantigo-benchmarks) - Performance comparisons with other validation libraries

## Use Cases

| Use Case | Why Pedantigo? |
|----------|----------------|
| **API Request Validation** | Validate incoming JSON, return structured errors |
| **LLM Structured Output** | Generate JSON Schema for function calling, validate responses |
| **Configuration Files** | Parse config with defaults, fail fast on invalid values |
| **Data Pipeline Input** | Ensure data quality at ingestion with detailed error paths |

## Feature Coverage

See [API_PARITY.md](API_PARITY.md) for detailed comparison with Pydantic v2 and go-playground/validator.

## License

MIT
