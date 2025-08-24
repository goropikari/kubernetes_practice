.PHONY: up
up:
	devpod up . --ide none

.PHONY: ssh
ssh:
	devpod ssh .

.PHONY: down
down:
	devpod delete .
