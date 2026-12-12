# Оценки The БЫК

[Открыть сайт — ratingthebyk.ru](https://ratingthebyk.ru/)

Мобильный сайт для компании друзей. Оценивайте блюда по вкусу и внешнему виду, выбирайте любимые блюда и сохраняйте личные заметки. Публичная лента поддерживает фильтры по автору и московской дате.

## Запуск

Для первого запуска скачайте текущую версию командой `git clone --depth 1 https://github.com/leemanch/-The-.git ratingthebyk`. Перейдите в `ratingthebyk` и выполните команды ниже.

```sh
cd byk
docker compose pull
docker compose up -d
curl -fsS http://127.0.0.1:28741/health
```

При переходе со сборки на сервере один раз выполните `git pull --ff-only` в прежней папке `byk`, чтобы получить новый `compose.yaml`. Для следующих версий приложения дождитесь успешной [сборки GitHub Actions](https://github.com/leemanch/-The-/actions/workflows/image.yml), затем выполните в этой же папке `docker compose pull` и `docker compose up -d`.

Порядок первого запуска, доступ к образу, настройку домена и резервное копирование см. в [руководстве администратора](byk/README.md).
