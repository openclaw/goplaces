# API key setup

`goplaces` uses Google Maps Platform APIs and requires a Google API key.

## Create and configure a key

1. Open the [Google Cloud Console](https://console.cloud.google.com/) and create or select a project.
2. In [APIs & Services → Library](https://console.cloud.google.com/apis/library), enable **Places API (New)**.
3. Enable **Routes API** if you plan to use `route` or `directions`.
4. In [APIs & Services → Credentials](https://console.cloud.google.com/apis/credentials), create an API key.
5. Restrict the key to **Places API (New)** and **Routes API**, plus any application restrictions appropriate for the machine that runs `goplaces`.
6. Export the key before running the CLI:

   ```sh
   export GOOGLE_PLACES_API_KEY="..."
   ```

Add the export to your shell configuration only if that file is private and appropriate for local secrets. The key can also be supplied with `--api-key`, but environment-based configuration avoids putting it in shell history and process arguments.

## Billing and quotas

Google Maps Platform usage is billed and quota-limited. Review the [Places API usage and billing documentation](https://developers.google.com/maps/documentation/places/web-service/usage-and-billing), set quota limits, and configure budget alerts before unattended or high-volume use.

`goplaces` does not proxy requests or manage credentials. Calls go to the configured Google endpoints unless you explicitly set an endpoint override.

## Read a private key file

On POSIX systems, `goplaces --api-key-file /path/to/key search "coffee"` reads
the key inside the process. Use a regular file with mode `0600` (or `0400`);
group or other permissions are rejected. LF and CRLF endings are accepted.
The file overrides `GOOGLE_PLACES_API_KEY`, conflicts with an explicit
`--api-key`, and fails without env fallback if unreadable, empty, or unsafe.
The key is not exported to the environment or included in errors. File input
fails closed on Windows, where mode bits cannot establish private ACLs;
use the existing environment or flag option there.

## macOS proxy certificates

On macOS, the CLI built with Go 1.27 or later honors `SSL_CERT_FILE` and `SSL_CERT_DIR`. For example, to use a trusted PEM bundle supplied by your proxy administrator for one command, run

```sh
SSL_CERT_FILE=/path/to/trusted-ca.pem goplaces search "coffee"
```

Setting either variable switches [Go’s certificate verification](https://go.dev/doc/go1.27#cryptox509) from macOS platform trust to roots on disk. Check both variables, including values inherited from your shell or launcher. Only use roots you trust to authenticate the endpoints receiving your API key. With both variables unset, macOS system trust applies.

Go 1.26 builds retain platform trust. On Go 1.27 builds, `GODEBUG=x509sslcertoverrideplatform=0` restores that behavior. The Go library follows the calling program’s trust settings.
