-include .env

.PHONY: auth-fmt auth-tidy auth-test auth-run auth-db-up auth-db-down auth-db-reset auth-migrate-up auth-migrate-down auth-migrate-status wallet-fmt wallet-run wallet-test wallet-tidy wallet-migrate-up wallet-migrate-down wallet-migrate-status

auth-fmt:
	$(MAKE) -C services/auth-service fmt

auth-tidy:
	$(MAKE) -C services/auth-service tidy

auth-run:
	$(MAKE) -C services/auth-service run

auth-test:
	$(MAKE) -C services/auth-service test

auth-db-up:
	$(MAKE) -C services/auth-service db-up

auth-db-down:
	$(MAKE) -C services/auth-service db-down

auth-db-reset:
	$(MAKE) -C services/auth-service db-reset

auth-migrate-up:
	$(MAKE) -C services/auth-service migrate-up

auth-migrate-down:
	$(MAKE) -C services/auth-service migrate-down

auth-migrate-status:
	$(MAKE) -C services/auth-service migrate-status


wallet-fmt:
	$(MAKE) -C services/wallet-service fmt

wallet-tidy:
	$(MAKE) -C services/wallet-service tidy

wallet-run:
	$(MAKE) -C services/wallet-service run

wallet-test:
	$(MAKE) -C services/wallet-service test

wallet-db-up:
	$(MAKE) -C services/wallet-service db-up

wallet-db-down:
	$(MAKE) -C services/wallet-service db-down

wallet-migrate-up:
	$(MAKE) -C services/wallet-service migrate-up

wallet-migrate-down:
	$(MAKE) -C services/wallet-service migrate-down

wallet-migrate-status:
	$(MAKE) -C services/wallet-service migrate-status
