# EasyPost API Examples

[![CI](https://github.com/EasyPost/examples/workflows/CI/badge.svg)](https://github.com/EasyPost/examples/actions?query=workflow%3ACI)

3,000+ code examples for using the EasyPost API across 7+ programming languages.

## Project Structure

- `carriers` code snippets that are used on our [Carriers](https://docs.easypost.com/carriers) guide pages.
- `dev` contain utilities to help facilitate the code in this repo such as the response and curl snippet generation suites
- `docs` code snippets that are shown on our [API Docs](https://docs.easypost.com). Each language will have its own subdirectory. Within each language directory are versioned directories for that language's client library
  - `responses` responses for each supported endpoint of our API. These responses coincide with the example snippets found in the `docs` directory. Each will give you a good idea of what to expect back from the EasyPost API
- `fixtures` mock data used as fixtures for our client library test suites, tooling, etc
- `guides` code snippets that are used on our [Guides](https://docs.easypost.com/guides/getting-started) pages. Each language will have its own subdirectory
- `style_guides` contain the style guides and configs for tooling we use in each public language we support
- `tools` contain example tools to use while interacting with the EasyPost API

> NOTE: filenames may not match language convention - this is intentional. Our documentation website uses these example snippets and expects folder/filenames to follow a certain templated naming convention.

## Usage

Most of the examples found here should run out of the box without any alterations required with the exception of substituting your own EasyPost object IDs where applicable and EasyPost API key.

```bash
# Install all language environments
just install

# Install a specific language environment
just install-python
```

Once installed, run an example like you would any other script or tool for that language.

## Development

### Conventions

When creating or updating examples, follow these baseline rules:

1. Keep snippets minimally viable and focused: import the library, create a client, perform one clear API call, and print/log the result. When that call needs an earlier response, such as buying a shipment, chain from the create response in the same snippet.
2. Preserve cross-language and cross-version consistency. Use existing `docs/<language>/current` snippets as precedent and keep endpoint/action naming aligned with curl.
3. Use fixture-aligned, open-source sample data only. Do not include real-person or real-business PII.
4. Examples should run as-is with no edits other than replacing placeholder API keys and object IDs.
5. For full standards (directory layout, naming, responses, placeholders, and versioning), see [`.agents/skills/ep-example-authoring/SKILL.md`](.agents/skills/ep-example-authoring/SKILL.md).

### New Major Versions

When the client libraries have a new major version released, we need to create a new versioned directory in every language directory for this project. This ensures that users who do not upgrade client libraries still have a set of examples specific to their version to reference. When a new major version is released, copy the `current` directory and rename it to the previous major version. Then, make any necessary changes to the `current` directory docs (usually syntax changes if applicable). Rinse and repeat for every language directory.

### Importance of `current` Directory

Our docs website submodule this `examples` repo so we can pull in stable example docs at various milestones. We use the `current` language directory to pull the doc snippets during the build process (the versioned directories are then retained for reference). As such, it's imperative that the `current` directory remains the most up-to-date set of docs and present in each langauge directory we have. We have tests in this project to ensure as much.
