# Checkout demo

Start Docker and install [Vigil](../../README.md#quickstart). Run these commands in this folder.

```sh
docker compose up -d
vigil -c vigil-shop --src . --read-only
```

One service logs a successful checkout and four intentional TypeErrors each minute. It has no published ports or network access. The host Vigil process can still contact your configured AI provider. Press `h` to scan recent logs or wait for the next cycle.

Inspect [line 42](src/orders.ts#L42). A member pays 129. The guest cart should total 139. Try wrapping the discount in `(cart.promo?.discount ?? 0)` and restarting with `docker compose restart api`. Inspect the new logs with `docker compose logs --since 10s api`.

Exit with `q` and remove the example container with `docker compose down`.
