dir                    := $(shell pwd)
data_path              := $(dir)/internal/store/sql
profile								  := 
env_path       				 := $(dir)/$(profile).env
env_path_active        := $(dir)/.env
service                := $(shell basename `git rev-parse --show-toplevel`)
migration_sql_path     := $(data_path)/migrations
migration_create_path  := $(migration_sql_path)
migrations_path        := /tmp/dobby-connect/$(service)/migrations/scripts
goose_format       		 := sql
models_path            := ${data_path}/db
queries_path           := ${data_path}/queries
db_driver              := ${DB_DRIVER}
gostart_lib            := github.com/kod2ulz/gostart
gostart_dir            := /code/kod2ulz/gostart
db_connection_string   := "user=${DB_USERNAME} password=${DB_PASSWORD} host=${DB_HOST} port=${DB_PORT} dbname=${DB_DATABASE} sslmode=disable"
git_branch             := $(shell git branch --show-current)
workflow                := deploy
docker_repo            := $(shell basename `git rev-parse --show-toplevel`)
docker_tag             := $(shell git rev-parse HEAD)
docker_tag_short       := $(shell git rev-parse --short HEAD)
docker_service         := dobby-connect
docker_org             := bindyaphilip

# migration
migration-status: validate-db-env pre-goose
	goose -dir $(migrations_path) $(db_driver) $(db_connection_string) status

migrate-up: validate-db-env pre-goose 
	goose -v -dir $(migrations_path) $(db_driver) $(db_connection_string) up

migrate-up-to: validate-db-env pre-goose
	goose -dir $(migrations_path) $(db_driver) $(db_connection_string) up-to ${until}

migrate-down: validate-db-env pre-goose
	goose -v -dir $(migrations_path) $(db_driver) $(db_connection_string) down

migrate-down-to: validate-db-env pre-goose
	goose -dir $(migrations_path) $(db_driver) $(db_connection_string) down-to ${until}

migrate-reset: validate-db-env pre-goose
	goose -dir $(migrations_path) $(db_driver) $(db_connection_string) reset

migrate-bounce: validate-db-env 
	make migrate-reset && make migrate-up

migration: validate-name sqlc-init
	goose -dir $(migration_create_path) create $(name) $(goose_format)

pre-goose: 
	mkdir -p $(migrations_path) && rm -rf $(migrations_path)/*.sql && cp $(migration_sql_path)/*.sql $(migrations_path) 

# db-model management
sqlc-init:
	mkdir -p $(data_path)/migrations ${models_path} ${queries_path}

sqlc:
	sqlc generate
doc:
	swag fmt
	swag init -g cmd/main.go --parseDependency --parseVendor --parseInternal

print-env: validate-env-file 
	$(shell cat $(env_path) | tr -d ' ' | egrep -v '^#|^$$' | xargs -L 1)

print-active-env-profile: validate-env-file 
	@echo 'active profile is $(profile)'

change-active-env-profile: validate-env-file 
	@echo changing active profile to '$(profile)';
	@cat $(env_path) > $(env_path_active) && make print-active-env-profile

env: 
	@if [ -z "${profile}" ]; then make print-env; else make -s change-active-env-profile ; fi

update-gostart: validate-tag
	go get -u $(gostart_lib)@$(tag)

autoupgrade-gostart:
	make update-gostart tag=$(shell git -C $(gostart_dir) rev-parse --short HEAD) && go mod tidy && go test ./...

validate-tag:
ifndef tag
	$(error tag is undefined. syntax: make <command> tag=xxx. when unsure, set tag=latest)
endif

validate-name:
ifndef name
	$(error name is undefined. please specify migration name as name=<do_some_stuff>)
endif

validate-env-file: validate-env-file-exists validate-env-file-not-empty

validate-env-file-exists:
	@if [ ! -f $(env_path) ]; then echo '$(profile).env file missing at $(env_path)'; false; fi

validate-env-file-not-empty:
	@if [ ! -s $(env_path) ]; then echo '$(profile).env file is empty'; false; fi

validate-db-env:
ifndef DB_DRIVER
	$(error DB_DRIVER is undefined. please define DB_DRIVER=<DATABASE_DRIVER>)
endif
ifndef DB_USERNAME
	$(error DB_USERNAME is undefined. please define DB_USERNAME=<DATABASE_USER>)
endif
ifndef DB_PASSWORD
	$(error DB_PASSWORD is undefined. please define DB_PASSWORD=<DATABASE_PASSWORD>)
endif
ifndef DB_DATABASE
	$(error DB_DATABASE is undefined. please define DB_DATABASE=<DATABASE_NAME>)
endif
ifndef DB_HOST
	$(error DB_HOST is undefined. please define DB_HOST=<DATABASE_HOST>)
endif
ifndef DB_PORT
	$(error DB_PORT is undefined. please define DB_PORT=<DATABASE_PORT>)
endif

# project dev workflow
packages:
	go mod download
	
tidy:
	go mod tidy
start:
	PRETTY_LOG_PRINT=true go run cmd/main.go
run: validate-env-file
	$(shell cat ${dir}/.env | tr -d ' ' | xargs -L 1) go run cmd/main.go

test:
	go test ./...

gh_ci: github_ci

gh_ci_stats: github_ci_status

github_ci:
	gh workflow run $(workflow).yaml --ref $(git_branch)

github_ci_status:
	gh workflow view $(workflow).yaml

# docker
docker-build: 
	docker build \
  --build-arg SERVICE=$(docker_service)  \
  --build-arg VERSION=$(docker_tag)  \
  -t $(docker_org)/$(docker_repo):$(docker_tag) . ;
	docker tag $(docker_org)/$(docker_repo):$(docker_tag) $(docker_org)/$(docker_repo):$(docker_tag_short) ;
	docker tag $(docker_org)/$(docker_repo):$(docker_tag) $(docker_org)/$(docker_repo):latest ;

docker-push: 
	docker push $(docker_org)/$(docker_repo):$(docker_tag) ;
	docker push $(docker_org)/$(docker_repo):$(docker_tag_short) ;
	docker push $(docker_org)/$(docker_repo):latest ;

docker-latest: 
	echo $(docker_tag)

docker: 
	make docker-build && make docker-push && echo $(docker_tag)
