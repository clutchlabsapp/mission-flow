ARG DNS_PROVIDERS="cloudflare route53 digitalocean godaddy namecheap google-domains googleclouddns easydns dnsmadeeasy"
FROM caddy:2-builder AS build
ARG DNS_PROVIDERS
RUN set -eux; args=""; for p in $DNS_PROVIDERS; do args="$args --with github.com/caddy-dns/$p"; done; \
    xcaddy build $args

FROM caddy:2-alpine
COPY --from=build /usr/bin/caddy /usr/bin/caddy
