deploy:
	docker compose down && sleep 2 && \
	git pull && sleep 2 && \
	docker volume rm daca-api_app_data || true &&  \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	docker compose up -d minio db && sleep 5 && \
	docker compose up -d && sleep 2
