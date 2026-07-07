# gateway
API gateway for job metadata management and healthcheck publishing

openssl genpkey -algorithm ed25519 -out private.pem
openssl pkey -in private.pem -pubout -out public.pem
