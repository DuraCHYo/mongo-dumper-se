# mongo_dump_images

Docker-образ с `mongodump`/`mongorestore` и CLI `mongo-backup` для
резервного копирования и восстановления MongoDB.

Образ собирается из `debian:bookworm-slim` и официального репозитория
MongoDB 8.0: в него устанавливается пакет `mongodb-database-tools`
(включает `mongodump`, `mongorestore`, `mongoexport` и другие утилиты).

`mongodump` из состава Database Tools 8.0 обратно совместим, поэтому один
образ подходит для MongoDB 8.0 и более ранних поддерживаемых версий
(7.0, 6.0, 5.0, 4.4).

## Образ

Образ публикуется в GHCR:

| Тег | Описание |
| --- | --- |
| `ghcr.io/durachyo/mongo-dumper-se:<version>` | Версия релиза, например `1.2.3` |
| `ghcr.io/durachyo/mongo-dumper-se:latest` | Последний релиз |

Версионный тег неизменен, `latest` перезаписывается при каждом релизе.

## Релиз

Релиз запускается пушем git-тега:

```bash
git tag v1.2.3
git push origin v1.2.3
```

Workflow `.github/workflows/release.yaml` запускает GoReleaser
(`.goreleaser.yaml`): он собирает CLI `mongo-backup`, формирует архивы для
Linux/macOS/Windows и пушит Docker-образ с `mongodb-database-tools`
(`mongodump`, `mongorestore`) и CLI `mongo-backup` в GHCR с тегами
`1.2.3` и `latest`.

## Локальная сборка

Собрать всё локально (бинарники и Docker-образ) без публикации:

```bash
goreleaser release --snapshot --clean
```

## Использование

Точка входа образа — `mongo-backup`.

Параметры CLI:

| Флаг | По умолчанию | Описание |
| --- | --- | --- |
| `-action` | `create` | Действие: `create` или `restore` |
| `-url` | `$DATABASE_CONNECTION_STRING` | Строка подключения MongoDB |
| `-inv` | `inventory.yml` | YAML-инвентарь (используется, если не задан `-url`) |
| `-archivePath` | `.` | Каталог для архива `*.bson.gz` |
| `-archiveName` | `mongodb.bson.gz` | Имя файла архива |

Создание бэкапа:

```bash
docker run --rm \
  -v /data/backups/mongo:/backup \
  ghcr.io/durachyo/mongo-dumper-se:latest \
  -action create \
  -url "mongodb://user:password@mongo:27017/?authSource=admin" \
  -archivePath /backup
```

Восстановление из архива:

```bash
docker run --rm \
  -v /data/backups/mongo:/backup \
  ghcr.io/durachyo/mongo-dumper-se:latest \
  -action restore \
  -url "mongodb://user:password@mongo:27017/?authSource=admin" \
  -archivePath /backup
```

Работу с `mongodump`/`mongorestore` напрямую тоже можно вызвать через образ:

```bash
docker run --rm --entrypoint mongodump \
  ghcr.io/durachyo/mongo-dumper-se:latest --version
```
