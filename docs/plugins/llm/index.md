---
sidebar_position: 1
description: LLM plugins are planned. Pedantigo core already provides Schema, SchemaJSON and SchemaLLM for LLM tool-use schema generation.
---

# LLM Plugins

Coming soon. Pedantigo already provides `Schema()`/`SchemaJSON()`/
`SchemaLLM()` for LLM tool-use schema generation in core (`validator`). A
dedicated LLM plugin category is planned for tighter integrations (e.g.
provider-specific structured-output adapters) using the same
`validator.UnmarshalInto` pattern as the [Echo Binder](../web/echo).
