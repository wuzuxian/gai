SHELL := /bin/bash

ROOT_DIR := $(patsubst %/,%,$(abspath $(dir $(lastword $(MAKEFILE_LIST)))))
COMPOSE_FILE ?= $(ROOT_DIR)/deploy/docker-compose/docker-compose.yaml
DOCKER_COMPOSE ?= docker compose

RUN_DIR := $(ROOT_DIR)/.run
LOG_DIR := $(RUN_DIR)/logs
BIN_DIR := $(RUN_DIR)/bin

SERVER_BIN := $(BIN_DIR)/server
SERVER_PID := $(RUN_DIR)/server.pid
WEB_PID := $(RUN_DIR)/web.pid
SERVER_LOG := $(LOG_DIR)/server.log
WEB_LOG := $(LOG_DIR)/web.log

SERVER_PORT ?= 8001
SERVER_CONFIG ?= $(ROOT_DIR)/server/etc/etc.yaml
WEB_PORT ?= 9527
MYSQL_PORT ?= 3306
REDIS_PORT ?= 6379
MYSQL_PASSWORD ?= 123456
MYSQL_DATABASE ?= jzero-admin
DRIVER_NAME ?= mysql
DATASOURCE ?= root:$(MYSQL_PASSWORD)@tcp(127.0.0.1:$(MYSQL_PORT))/$(MYSQL_DATABASE)?charset=utf8mb4&parseTime=True&loc=Local
REDIS_MINI_REDIS ?= false
REDIS_HOST ?= 127.0.0.1:$(REDIS_PORT)
PNPM ?= pnpm
NODE ?= node

COMPOSE = $(DOCKER_COMPOSE) -f "$(COMPOSE_FILE)"

.PHONY: help up start down stop restart \
	containers-start containers-stop containers-down containers-status containers-logs \
	server-build server-start server-stop server-restart server-logs \
	web-install web-start web-stop web-restart web-logs web-build \
	status build clean

help:
	@echo "jzero-admin local development"
	@echo ""
	@echo "Usage:"
	@echo "  make up                 Start MySQL/Redis containers, backend server and web frontend"
	@echo "  make down               Stop web frontend, backend server and MySQL/Redis containers"
	@echo "  make restart            Restart all (down + up)"
	@echo ""
	@echo "Granular:"
	@echo "  make containers-start   Start compose services: mysql, redis"
	@echo "  make containers-stop    Stop compose services: mysql, redis"
	@echo "  make containers-down    Stop and remove compose services (data is preserved)"
	@echo "  make server-start       Build and start backend on :$(SERVER_PORT)"
	@echo "  make server-stop        Stop backend"
	@echo "  make web-start          Start Vite dev server on :$(WEB_PORT)"
	@echo "  make web-stop           Stop Vite dev server"
	@echo ""
	@echo "Other:"
	@echo "  make status             Show containers and local app status"
	@echo "  make server-logs        Tail backend log"
	@echo "  make web-logs           Tail frontend log"
	@echo "  make containers-logs    Tail MySQL/Redis container logs"
	@echo "  make build              Build backend binary and frontend production bundle"
	@echo "  make clean              Stop apps and remove .run artifacts"
	@echo ""
	@echo "Variables: SERVER_PORT=$(SERVER_PORT) SERVER_CONFIG=$(SERVER_CONFIG)"
	@echo "           WEB_PORT=$(WEB_PORT) MYSQL_PORT=$(MYSQL_PORT) REDIS_PORT=$(REDIS_PORT)"
	@echo "           DRIVER_NAME=$(DRIVER_NAME) DATASOURCE=$(DATASOURCE)"
	@echo "           REDIS_MINI_REDIS=$(REDIS_MINI_REDIS) REDIS_HOST=$(REDIS_HOST)"
	@echo "Note: SERVER_PORT must match rest.port in SERVER_CONFIG (default server/etc/etc.yaml)."

up: server-start web-start

start: up

down:
	@$(MAKE) --no-print-directory web-stop
	@$(MAKE) --no-print-directory server-stop
	@$(MAKE) --no-print-directory containers-stop

stop: down

restart:
	@$(MAKE) --no-print-directory down
	@$(MAKE) --no-print-directory up

# ---------- containers ----------

containers-start:
	@echo "Starting mysql and redis containers..."
	@$(COMPOSE) up -d mysql redis
	@echo "Waiting for mysql and redis to be ready..."
	@set -e; \
	for i in $$(seq 1 60); do \
		if $(COMPOSE) exec -T mysql mysqladmin ping -h 127.0.0.1 -uroot -p"$(MYSQL_PASSWORD)" --silent >/dev/null 2>&1 \
			&& $(COMPOSE) exec -T redis redis-cli ping 2>/dev/null | grep -q PONG; then \
			echo "MySQL and Redis are ready."; \
			exit 0; \
		fi; \
		sleep 1; \
	done; \
	echo "Timed out waiting for MySQL/Redis."; \
	exit 1

containers-stop:
	@echo "Stopping mysql and redis containers..."
	@$(COMPOSE) stop mysql redis || true

containers-down:
	@echo "Stopping and removing compose containers..."
	@$(COMPOSE) down

containers-status:
	@$(COMPOSE) ps mysql redis || true

containers-logs:
	@$(COMPOSE) logs -f mysql redis

# ---------- backend ----------

server-build:
	@mkdir -p "$(BIN_DIR)"
	@echo "Building backend..."
	@cd "$(ROOT_DIR)/server" && go build -o "$(SERVER_BIN)" .

server-start: containers-start server-build
	@mkdir -p "$(LOG_DIR)"
	@if [ -s "$(SERVER_PID)" ] && kill -0 "$$(cat "$(SERVER_PID)")" 2>/dev/null; then \
		echo "Server is already running (pid $$(cat "$(SERVER_PID)"))."; \
	else \
		rm -f "$(SERVER_PID)"; \
		if (exec 3<>/dev/tcp/127.0.0.1/$(SERVER_PORT)) 2>/dev/null; then \
			echo "Port $(SERVER_PORT) is already in use. Stop the process occupying it first."; \
			exit 1; \
		fi; \
		echo "Starting server on :$(SERVER_PORT) ($(DRIVER_NAME))..."; \
		( cd "$(ROOT_DIR)/server" && exec setsid bash -c 'echo $$$$ > "$$1"; shift; exec "$$@"' _ "$(SERVER_PID)" env "DRIVER_NAME=$(DRIVER_NAME)" "DATASOURCE=$(DATASOURCE)" "REDIS_MINI_REDIS=$(REDIS_MINI_REDIS)" "REDIS_HOST=$(REDIS_HOST)" "$(SERVER_BIN)" server --config "$(SERVER_CONFIG)" ) > "$(SERVER_LOG)" 2>&1 < /dev/null & \
		for i in $$(seq 1 60); do \
			if curl -sf "http://127.0.0.1:$(SERVER_PORT)/api/version" >/dev/null 2>&1; then \
				echo "Server started (pid $$(cat "$(SERVER_PID)")), log: $(SERVER_LOG)"; \
				exit 0; \
			fi; \
			if [ -s "$(SERVER_PID)" ] && ! kill -0 "$$(cat "$(SERVER_PID)")" 2>/dev/null; then \
				echo "Server exited unexpectedly. Last log lines:"; \
				tail -n 50 "$(SERVER_LOG)" || true; \
				rm -f "$(SERVER_PID)"; \
				exit 1; \
			fi; \
			sleep 1; \
		done; \
		echo "Timed out waiting for server. Last log lines:"; \
		tail -n 50 "$(SERVER_LOG)" || true; \
		exit 1; \
	fi

server-stop:
	@if [ -s "$(SERVER_PID)" ]; then \
		pid=$$(cat "$(SERVER_PID)"); \
		if kill -0 "$$pid" 2>/dev/null; then \
			echo "Stopping server (pid $$pid)..."; \
			kill -TERM -- -"$$pid" 2>/dev/null || kill -TERM "$$pid" 2>/dev/null || true; \
			for i in $$(seq 1 50); do kill -0 "$$pid" 2>/dev/null || break; sleep 0.2; done; \
			if kill -0 "$$pid" 2>/dev/null; then kill -KILL -- -"$$pid" 2>/dev/null || kill -KILL "$$pid" 2>/dev/null || true; fi; \
			echo "Server stopped."; \
		else \
			echo "Server is not running (stale pidfile)."; \
		fi; \
		rm -f "$(SERVER_PID)"; \
	else \
		echo "Server is not running."; \
	fi

server-restart:
	@$(MAKE) --no-print-directory server-stop
	@$(MAKE) --no-print-directory server-start

server-logs:
	@mkdir -p "$(LOG_DIR)"; touch "$(SERVER_LOG)"
	@tail -n 100 -f "$(SERVER_LOG)"

# ---------- frontend ----------

web-install:
	@if [ ! -f "$(ROOT_DIR)/web/node_modules/vite/bin/vite.js" ]; then \
		echo "Installing frontend dependencies..."; \
		cd "$(ROOT_DIR)/web" && $(PNPM) install --frozen-lockfile; \
	fi

web-start: web-install
	@mkdir -p "$(LOG_DIR)"
	@if [ -s "$(WEB_PID)" ] && kill -0 "$$(cat "$(WEB_PID)")" 2>/dev/null; then \
		echo "Web is already running (pid $$(cat "$(WEB_PID)"))."; \
	else \
		rm -f "$(WEB_PID)"; \
		if (exec 3<>/dev/tcp/127.0.0.1/$(WEB_PORT)) 2>/dev/null; then \
			echo "Port $(WEB_PORT) is already in use. Stop the process occupying it first."; \
			exit 1; \
		fi; \
		echo "Starting web on :$(WEB_PORT) (proxy -> http://localhost:$(SERVER_PORT))..."; \
		( cd "$(ROOT_DIR)/web" && exec setsid bash -c 'echo $$$$ > "$$1"; shift; exec "$$@"' _ "$(WEB_PID)" env BROWSER=none "VITE_SERVICE_BASE_URL=http://localhost:$(SERVER_PORT)" $(NODE) "$(ROOT_DIR)/web/node_modules/vite/bin/vite.js" --mode test --host 0.0.0.0 --port $(WEB_PORT) ) > "$(WEB_LOG)" 2>&1 < /dev/null & \
		for i in $$(seq 1 60); do \
			if curl -sf "http://127.0.0.1:$(WEB_PORT)/" >/dev/null 2>&1; then \
				echo "Web started (pid $$(cat "$(WEB_PID)")), url: http://localhost:$(WEB_PORT), log: $(WEB_LOG)"; \
				exit 0; \
			fi; \
			if [ -s "$(WEB_PID)" ] && ! kill -0 "$$(cat "$(WEB_PID)")" 2>/dev/null; then \
				echo "Web exited unexpectedly. Last log lines:"; \
				tail -n 50 "$(WEB_LOG)" || true; \
				rm -f "$(WEB_PID)"; \
				exit 1; \
			fi; \
			sleep 1; \
		done; \
		echo "Timed out waiting for web. Last log lines:"; \
		tail -n 50 "$(WEB_LOG)" || true; \
		exit 1; \
	fi

web-stop:
	@if [ -s "$(WEB_PID)" ]; then \
		pid=$$(cat "$(WEB_PID)"); \
		if kill -0 "$$pid" 2>/dev/null; then \
			echo "Stopping web (pid $$pid)..."; \
			kill -TERM -- -"$$pid" 2>/dev/null || kill -TERM "$$pid" 2>/dev/null || true; \
			for i in $$(seq 1 50); do kill -0 "$$pid" 2>/dev/null || break; sleep 0.2; done; \
			if kill -0 "$$pid" 2>/dev/null; then kill -KILL -- -"$$pid" 2>/dev/null || kill -KILL "$$pid" 2>/dev/null || true; fi; \
			echo "Web stopped."; \
		else \
			echo "Web is not running (stale pidfile)."; \
		fi; \
		rm -f "$(WEB_PID)"; \
	else \
		echo "Web is not running."; \
	fi

web-restart:
	@$(MAKE) --no-print-directory web-stop
	@$(MAKE) --no-print-directory web-start

web-logs:
	@mkdir -p "$(LOG_DIR)"; touch "$(WEB_LOG)"
	@tail -n 100 -f "$(WEB_LOG)"

web-build: web-install
	@cd "$(ROOT_DIR)/web" && $(PNPM) build

# ---------- misc ----------

build: server-build web-build

status:
	@echo "== Containers =="
	@$(COMPOSE) ps mysql redis || true
	@echo "== Server =="
	@if [ -s "$(SERVER_PID)" ] && kill -0 "$$(cat "$(SERVER_PID)")" 2>/dev/null; then \
		echo "running (pid $$(cat "$(SERVER_PID)")) http://localhost:$(SERVER_PORT)"; \
	else echo "stopped"; fi
	@echo "== Web =="
	@if [ -s "$(WEB_PID)" ] && kill -0 "$$(cat "$(WEB_PID)")" 2>/dev/null; then \
		echo "running (pid $$(cat "$(WEB_PID)")) http://localhost:$(WEB_PORT)"; \
	else echo "stopped"; fi

clean: web-stop server-stop
	@rm -rf "$(RUN_DIR)"
	@echo "Removed $(RUN_DIR)."
