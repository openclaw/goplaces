# Autocomplete

Autocomplete returns place + query suggestions for partial text.

## CLI

```bash
goplaces autocomplete "cof" \
  --session-token "goplaces-demo" \
  --limit 5 \
  --language en \
  --region US
```

Optional location bias:

```bash
goplaces autocomplete "pizza" --lat 40.7411 --lng -73.9897 --radius-m 1500
```

## Library

```go
response, err := client.Autocomplete(ctx, goplaces.AutocompleteRequest{
    Input:        "cof",
    SessionToken: "goplaces-demo",
    Limit:        5,
    Language:     "en",
    Region:       "US",
})
```

## Notes

- Use a fresh token for each autocomplete session. Only `autocomplete` accepts the token. The current `details` command and Go request cannot complete a session with that token. See [Google’s session pricing](https://developers.google.com/maps/documentation/places/web-service/session-pricing) before relying on session billing.
- Limit is applied client-side after the API response.

`--radius-m` also accepts the shorter `--radius` spelling.
