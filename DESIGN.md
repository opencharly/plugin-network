# DESIGN.md — plugin-network: the type `network`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `network`, which this repository serves. Its rules have ids of their own, `D-NETWORK-<n>`.

**D-NETWORK-1 The capability type `network` is a network that several deployments share, named by its
author.** One node provides it under `provide:`; every node that needs or uses it joins it under `need:` or
`use:`.

**D-NETWORK-2 The node that provides a network is realized before those that use it and removed after
them.** Its driver creates the network when that node is realized and removes it when the node is `absent`;
the driver of a node that needs or uses it attaches it.

**D-NETWORK-3 Under `need:`, a deployment does not start when no node provides the network; under `use:` it
then starts without it.** A network gives no way out to the internet; that is the type `outbound`.

## Shapes

`schema/network.cue` holds `#NetworkType`: the row of the type with its `key`, `need`, `use` and `provide`.
