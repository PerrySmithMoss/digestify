.PHONY: api worker

api:
	cd server && air -c .air.api.toml

worker:
	cd server && air -c .air.worker.toml
