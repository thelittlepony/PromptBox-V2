# promptbox v2 api
## Key changes from v1
- ID Length: Increased from 6 to 24 characters.
- Metadata: Added tags (list), nsfw (bool), and creepy (bool).
- Localization: Descriptions and actual prompts are now nested under language codes.

`P.S: All data created by Gemini 3 Flash, for demo purposes. It fully complies with our internal documentation.`

## All types
```go
const (
	TypeRepoInfo      = "ru.tlpteam.PromptBox.V2.Type.RepoInfo"
	TypePrompts       = "ru.tlpteam.PromptBox.V2.Type.Prompts"
	TypePrompt        = "ru.tlpteam.PromptBox.V2.Type.Prompt"
	TypeMsgCreated    = "ru.tlpteam.PromptBox.V2.Type.Message.Created"
	TypeMsgDeleted    = "ru.tlpteam.PromptBox.V2.Type.Message.Deleted"
	TypeErrorGeneric  = "ru.tlpteam.PromptBox.V2.Type.Error.Generic"
	TypeErrorFormat   = "ru.tlpteam.PromptBox.V2.Type.Error.InvalidFormat"
	TypeErrorNotFound = "ru.tlpteam.PromptBox.V2.Type.Error.NotFound"
	TypeErrorAuth     = "ru.tlpteam.PromptBox.V2.Type.Error.Unauthorized"
)
```

## Headers
```
TlpApiKey: str // api key, for POST/DELETE requests
```

## GET /api/v2/repoinfo
`Basic information about the repository`

`Responds:`
```json
{
    "type": "ru.tlpteam.PromptBox.V2.Type.RepoInfo",
    "name": "My PromptBox server",
    "description": "PromptBox server",
    "version": "2.0.0"
}
```

## GET /api/v2/prompts
`List of prompts with metadata and tags`

`Responds:`
```json
{
    "type": "ru.tlpteam.PromptBox.V2.Type.Prompts",
    "prompts": [
        {
            "id": "507f1f77bcf86cd799439011",
            "name": "Asgore",
            "tags": ["deltarune", "undertale"],
            "nsfw": false,
            "creepy": false,
            "author": "thelittlepony"
        },
        {
            "id": "64b2a1f8e4b0a123456789ab",
            "name": "Relsay",
            "tags": ["deltarune", "creepypasta"],
            "nsfw": false,
            "creepy": true,
            "author": "thelittlepony"
        }
    ]
}
```

## POST /api/v2/prompts
`Create prompt`

`Accepts:`
```json
{
    "author": "thelittlepony",
    "tags": ["deltarune", "darkner"],
    "nsfw": false,
    "creepy": false,
    "localization": {
        "en": {
            "name": "Lancer",
            "short_description": "Ho-ho-ho! The bad guy!",
            "long_description": "The Prince of Spades. He's very round and likes his bicycle.",
            "prompts": [
                {"model": "all", "prompt": "You are Lancer from Deltarune. Be goofy and call everyone 'clowns'."}
            ]
        },
        "ru": {
            "name": "Лансер",
            "short_description": "Хо-хо-хо! Плохой парень!",
            "long_description": "Принц Пик. Он очень круглый и обожает свой велик.",
            "prompts": [
                {"model": "all", "prompt": "Ты — Лансер из Deltarune. Будь придурковатым и называй всех 'клоунами'."}
            ]
        }
    }
}
```

`Responds:`
```json
{
    "type": "ru.tlpteam.PromptBox.V2.Type.Message.Created",
    "id": "5f9b7a1c2d3e4f5a6b7c8d9e",
    "message": "Prompt created successfully"
}
```

## GET /api/v2/prompts/:id
`Detailed info with full localization support`

`Responds:`
```json
{
    "type": "ru.tlpteam.PromptBox.V2.Type.Prompt",
    "id": "64b2a1f8e4b0a123456789ab",
    "author": "thelittlepony",
    "nsfw": false,
    "creepy": true,
    "tags": ["deltarune", "creepypasta"],
    "localization": {
        "en": {
            "name": "Relsay",
            "short_description": "A dark reflection of the prince.",
            "long_description": "Based on a Deltarune creepypasta. He's watching you from the shadows.",
            "prompts": [
                {"model": "all", "prompt": "You are Relsay. Speak in cryptic, distorted messages."}
            ]
        },
        "ru": {
            "name": "Релсей",
            "short_description": "Темное отражение принца.",
            "long_description": "На основе крипипасты по Deltarune. Он следит за тобой из теней.",
            "prompts": [
                {"model": "all", "prompt": "Ты — Релсей. Говори загадочными, искаженными фразами."}
            ]
        }
    }
}
```