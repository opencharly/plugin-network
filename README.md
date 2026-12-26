# plugin-network

The capability type `network`: a network that several deployments share.

## What it provides

- `type:network` — an entry of `need:`, `use:` or `provide:` that names a network that several deployments share.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  network: '@github.com/opencharly/plugin-network:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-network/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
database:
  description: Holds the data.
  provide:
    network:
      backend: {}
web:
  description: Serves the pages.
  need:
    network:
      backend: {}
```

- The name of the network is yours. One node provides it, and every node that needs or uses it joins it.
- The node that provides the network starts before the others and ends after them.
- Under `need:`, a deployment does not start when no node provides the network. Under `use:`, it then starts without it.
- A network gives no way out to the internet. That is the type `outbound`.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-network/plugin-network/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
