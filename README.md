# github-activity-cli

CLI-утилита для просмотра недавней активности пользователя GitHub в терминале. Использует [GitHub Events API](https://docs.github.com/en/rest/activity/events), без внешних зависимостей.

Решение задачи [GitHub User Activity](https://roadmap.sh/projects/github-user-activity) с roadmap.sh.

## Установка

```bash
git clone https://github.com/artemydottech/github-activity.git
cd github-activity
go build -o github-activity
```

## Использование

```bash
github-activity artemydottech
```

Пример:

```bash
$ github-activity artemydottech
- Pushed 3 commits to artemydottech/developer-roadmap
- Opened a new issue in artemydottech/developer-roadmap
- Starred artemydottech/developer-roadmap
```

## Возможности

- Получение событий через `https://api.github.com/users/<username>/events`
- Обработка ошибок: несуществующий пользователь, сбои сети, ответы API
- Без внешних библиотек — только стандартная библиотека

## Лицензия

MIT
