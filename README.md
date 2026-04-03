# valkeystore

> **⚠️ Note:** This library was written using AI and may not be working flawlessly. Please review the code, use with caution, and test thoroughly before deploying to production.

A [Valkey](https://github.com/valkey-io/valkey-go) based session store for [SCS](https://github.com/alexedwards/scs).

## Setup

You should follow the instructions to [setup a client](https://www.google.com/search?q=https://pkg.go.dev/github.com/valkey-io/valkey-go%23NewClient), and pass the client interface to `valkeystore.New()` to establish the session store.

## Example

```go
package main

import (
	"io"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/valkey-io/valkey-go"
	"github.com/debarbarinantoine/valkeystore" 
)

var sessionManager *scs.SessionManager

func main() {
	// Establish a connection to Valkey.
	client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{"127.0.0.1:6379"}})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	// Initialize a new session manager and configure it to use valkeystore as the session store.
	sessionManager = scs.New()
	sessionManager.Store = valkeystore.New(client)

	mux := http.NewServeMux()
	mux.HandleFunc("/put", putHandler)
	mux.HandleFunc("/get", getHandler)

	http.ListenAndServe(":4000", sessionManager.LoadAndSave(mux))
}

func putHandler(w http.ResponseWriter, r *http.Request) {
	sessionManager.Put(r.Context(), "message", "Hello from a session!")
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	msg := sessionManager.GetString(r.Context(), "message")
	io.WriteString(w, msg)
}
```

## Expired Session Cleanup

Valkey will [automatically remove](https://valkey.io/commands/expire/) expired session keys.

## Key Collisions

By default keys are in the form `scs:session:<token>`. For example:

```
"scs:session:ZnirGwi2FiLwXeVlP5nD77IpfJZMVr6un9oZu2qtJrg"
```

Because the token is highly unique, key collisions are not a concern. But if you're configuring *multiple session managers*, both of which use `valkeystore`, then you may want the keys to have a different prefix depending on which session manager wrote them. You can do this by using the `NewWithPrefix()` method like so:

```go
client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{"127.0.0.1:6379"}})
if err != nil {
    panic(err)
}

sessionManagerOne = scs.New()
sessionManagerOne.Store = valkeystore.NewWithPrefix(client, "scs:session:1:")

sessionManagerTwo = scs.New()
sessionManagerTwo.Store = valkeystore.NewWithPrefix(client, "scs:session:2:")
```

## Iterating over all Sessions

If you intend to use the `sessionstore.Iterate()` function to iterate over all sessions on a busy Valkey server with many keys stored, be warned that this can take a long time and is therefore probably only interesting for debugging purposes.