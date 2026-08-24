# VerticalResponse API example

A small OAuth2 example for connecting an application, reading contacts and lists,
refreshing tokens, and revoking access.

```sh
go install github.com/VerticalResponse/vr2_api_example@latest
vr2_api_example
```

Open <http://localhost:9190>. Create a **Delegated app** under **API Applications**
in your VerticalResponse account, set its Redirect URI to
`http://localhost:9190/callback`, and enter its Client ID and Client secret.

Credentials and tokens are kept in memory for the browser session.

Optional settings: `VR_API_URL`, `VR_AUTH_URL`, `VR_REDIRECT_URL`, and `VR_ADDR`.
The defaults use the live VerticalResponse service and listen on `:9190`.
