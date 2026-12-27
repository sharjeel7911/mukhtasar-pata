Bugs

1. The retry on a code collision doesn't work (internal/server/create.go, the loop in createLink). err from CreateLink only exists inside the if. The later errors.Is(err, store.ErrCodeTaken) checks the err from GenerateRandomCode, which is nil, so the first collision returns an error instead of retrying. I found this by reading the code, since a collision is too rare to trigger by hand. The fix:
   err = s.store.CreateLink(link)
   if err == nil {
   return link, nil
   }
   if !errors.Is(err, store.ErrCodeTaken) {
2. mailto:a@example.com is accepted and saved as http://mailto:a@example.com. You add http:// to anything without ://, so mailto:a is read as a username.

Still missing

- Redirects: GET /{code} returns 404, as your README says. This is the next thing to build. It should check HasExpired and call AddClick.
- Persistence: DataFile is configured but unused, and still says chota-url.json.
- Auth: APIKey is unused, so anyone who can reach the server can list and delete links.
- Tests: internal/server has none. shortcode is at 92% coverage and store at 96%.
