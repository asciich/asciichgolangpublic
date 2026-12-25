# aiutils

Utilities for working with AI tools and AI providers.

This package provides functions to concatenate files into a single knowledge file which can be passed to an LLM as knowledge (`ConcatFilesToKnowledgeFile`) and to split such a knowledge file back into the original files (`ExtractKnowledgeFileToFiles`).

## Subpackages

* [aiproviders](./aiproviders/): AI provider specific implementations used to automatically configure products like OpenHands for a specific AI provider.
* [copilotutils](./copilotutils/): Work with GitHub Copilot CLI in containerized environments.
* [ollamautils](./ollamautils/): Work with Ollama (run it e.g. in Docker and send prompts to it).
* [openwebuiutils](./openwebuiutils/): Work with OpenWebUI.

## Specifications

For specifications see [aiutils.spec.md](aiutils.spec.md)
