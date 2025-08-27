.PHONY: api worker web

api:
	cd server && air -c .air.api.toml

worker:
	cd server && air -c .air.worker.toml

web:
	cd client && npm run dev
