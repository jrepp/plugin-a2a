# plugin-a2a

Minimal A2A multi-agent host with local plugin discovery, plus a sample echo agent.

## Quickstart

Build the sample plugin and host:

```sh
make plugin-echo
make host
```

Run the host (default agent is `echo`):

```sh
./bin/a2a-host -default-agent echo
```

Send a JSON-RPC request to the echo agent:

```sh
curl -sS -X POST http://localhost:8080/agents/echo \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"message/send","params":{"message":{"messageId":"msg-1","role":"user","parts":[{"kind":"text","text":"hello"}]}}}'
```

## Routing

- Path: `/agents/{agent}/...` (default)
- Header: `x-a2a-agent-id: {agent}`
- Subdomain: `{agent}.host` (set `-base-domain` on the host)

## Proto generation

```sh
make tools
make proto
make proto-gen
```

## Tests

```sh
make test
```

Integration test (requires Docker):

```sh
go test ./integration -run TestMultiAgentRoutingRoundTrip
```
