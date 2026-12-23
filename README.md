# immich-go-sdk-example

A small command-line program that checks connectivity to an
[Immich](https://immich.app) server using
[immich-go-sdk](https://github.com/harrisonhjones/immich-go-sdk).

It pings the server and prints the server version. If you pass an API key, it
also makes an authenticated call and prints the server's about info (server and
Node.js versions).

## Prerequisites

- Go 1.26 or newer
- An Immich server you can reach
- (Optional) an Immich API key. In the Immich web UI, open **Account Settings**
  > **API Keys** > **New API Key**, give it a name, and copy the key. Without a
  key, only the ping and version checks run.

## Running the example

```sh
go run . -server https://your-immich-server -api-key YOUR_API_KEY
```

`-server` is the base URL of your Immich server, without `/api`. `-api-key` is
optional. Run with `-h` to see usage.

## SDK version and import path

This example imports the SDK as:

```go
import immich "harrisonhjones.com/immich-go-sdk/v4/sdk"
```

and requires `harrisonhjones.com/immich-go-sdk/v4` (see [`go.mod`](go.mod) for
the exact tag).

The SDK's module path carries Immich's **major version**. This SDK tracks
Immich v4, so the path ends in `/v4`. When Immich ships v5, the SDK moves to
`harrisonhjones.com/immich-go-sdk/v5`, and you'll need to change the import to
`harrisonhjones.com/immich-go-sdk/v5/sdk` and run
`go get harrisonhjones.com/immich-go-sdk/v5@latest`. See the
[SDK README](https://github.com/harrisonhjones/immich-go-sdk#readme) for
details on versions and tags.
