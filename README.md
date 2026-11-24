# SDC Bot (Go)

Discord-бот [server-discord.com](https://server-discord.com/) — ап серверов на мониторинге.

Замена JS-бота (`discord.js`) на Go (`discordgo`).

## Run

```bash
cp .env.example .env
# fill DISCORD_TOKEN, DB*, optional WEBHOOK_URL, METRIC_API_URL, DEV_GUILD_ID
# optional VK_TOKEN / TELEGRAM_TOKEN to publish large guilds
go run .
```

`DEV_GUILD_ID` — регистрация slash-команд только в этой гильдии (dev). Пусто = global.

## Layout

- `bot/` — шарды, thin guild cache, auto-respawn, slash registration
- `commands/` — `/up` `/info` `/link` `/shards` `/remove`
- `events/` — InteractionCreate, GuildCreate/Delete/Update
- `domain/` — бизнес-правила (UP delta, pins, season)
- `store/` — MariaDB + shared captcha store
- `integrations/` — webhook, metrics
- `jobs/` — hourly is_bot sync, presence rotation
- `publish/` — очередь постов в VK и Telegram (бывший publish-bot)

## Публикации VK / Telegram

Если задан `VK_TOKEN` и/или `TELEGRAM_TOKEN`, бот постит серверы с `members > 100` и `is_bot = 1`.

Текст поста тот же, что у publish-bot: название, описание, ссылка `https://server-discord.com/{id}` и хештеги из `legacy_tags`. При старте очередь заполняется одним запросом. Дальше сервер попадает в неё из `GuildCreate`, если участников больше 100, и из `GuildUpdate`, когда число участников переходит этот порог. Отправка — один сервер раз в 15 минут (`PUBLISH_SEND_INTERVAL`). Каналы по умолчанию те же (`VK_CHANNEL_ID=-204249723`, `TELEGRAM_CHANNEL_ID=-1001959484763`).

Уже отправленные id пишутся в `publish-data.json` — JSON-массив, как `data.json` у publish-bot. Чтобы не запостить серверы заново, укажи в `PUBLISH_DATA_FILE` путь к старому `data.json`. Пустые токены выключают публикацию.
