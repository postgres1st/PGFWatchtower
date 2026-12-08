# --- Go-related variables ----------------------------------------------------------------
GO_VERSION := $(shell grep '^go ' $(CURDIR)/../go.mod | awk '{print $$2}')


## RPM Build Images
rpmbuild-el9: ## Build rpmbuild Docker image for EL9 (Rocky Linux 9)
	cd docker/rpmbuild && docker build -t perconalab/rpmbuild:3 -f Dockerfile.el9 .

rpmbuild-hetzner-el9: ## Build rpmbuild Docker image for Hetzner (Rocky Linux 9)
	cd docker/rpmbuild && \
	docker build \
	-t perconalab/rpmbuild:3-hetzner \
	-f Dockerfile.hetzner-el9 \
	--build-arg GO_VERSION=$(GO_VERSION) \
	.

rpmbuild-all: rpmbuild-el9 rpmbuild-hetzner-el9 ## Build all rpmbuild Docker images

check:
	echo "TODO: Since update.yml has been deprecated, see if other playbooks need to be linted"
	# ansible-playbook --syntax-check ansible/pmm-docker/main.yml
	# ansible-playbook --check ansible/pmm-docker/main.yml
	# ansible-lint ansible/pmm-docker/main.yml
