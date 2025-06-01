deploy:
	docker compose -f docker-compose.apps.yaml down && sleep 2 && \
	docker volume rm -f daca-api_app_data || true && \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.apps.yaml up -d && sleep 2

deploy-databases:
	docker compose -f docker-compose.databases.yaml down && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.databases.yaml up -d && sleep 5

tag:
	@echo "Current branch: $$(git branch --show-current)"
	@read -p "Enter tag name: " tag_name; \
	if [ -z "$$tag_name" ]; then \
		echo "Tag name cannot be empty"; \
		exit 1; \
	fi; \
	read -p "Enter release notes (optional): " release_notes; \
	echo "Creating tag: $$tag_name"; \
	git tag -a $$tag_name -m "Release $$tag_name" && \
	echo "Tag $$tag_name created successfully"; \
	echo "Pushing tag to origin..."; \
	git push origin $$tag_name && \
	echo "Creating GitHub release..."; \
	if [ -z "$$release_notes" ]; then \
		gh release create $$tag_name --title "Release $$tag_name" --generate-notes; \
	else \
		gh release create $$tag_name --title "Release $$tag_name" --notes "$$release_notes"; \
	fi && \
	echo "GitHub release created successfully!"
