Build and start the app:
```bash
docker-compose up --build -d
```

Run backend tests
```bash
docker-compose run --rm backend-test go test -v ./...
```

Check logs
```bash
docker-compose logs -f backend
```