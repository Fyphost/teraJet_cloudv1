.PHONY: help backend-run backend-worker backend-build backend-test backend-migrate frontend-dev frontend-build

help:
	@echo "Fyphost top-level make targets:"
	@echo "  backend-run       run API server"
	@echo "  backend-worker    run Asynq worker"
	@echo "  backend-build     compile both binaries"
	@echo "  backend-test      run Go tests"
	@echo "  backend-migrate   apply SQL migrations"
	@echo "  frontend-dev      run Nuxt dev server"
	@echo "  frontend-build    build Nuxt for production"

backend-run:
	$(MAKE) -C backend run-api

backend-worker:
	$(MAKE) -C backend run-worker

backend-build:
	$(MAKE) -C backend build

backend-test:
	$(MAKE) -C backend test

backend-migrate:
	$(MAKE) -C backend migrate

frontend-dev:
	cd frontend && pnpm dev

frontend-build:
	cd frontend && pnpm build
