# promptbox v1 api
## GET /api/v1/repoinfo
`Basic information about the repository`

`Responds:`
```json
{
    "name": "My PromptBox server",
    "description": "PromptBox server",
    "maintainer": "Unknown",
    "version": "1.0.0"
}
```

## GET /api/v1/prompts
`List of prompts`

`Responds:`
```json
[
    {
        "id": "aaabb1",
        "name": "Ralsei",
        "short_description": "The fluffy prince from Deltarune",
        "author": "thelittlepony"
    },
    {
        "id": "aaabb2",
        "name": "Papyrus",
        "short_description": "DO YOU WANT SPAGHETTI?",
        "author": "thelittlepony"
    }
]
```

## POST /api/v1/prompts
`Create prompt`

`Accepts:`
```json
{
    "name": "Lancer",
    "author": "thelittlepony",
    "short_description": "Ho-ho-ho! The bad guy!",
    "long_description": "The Prince of Spades who rides a bicycle with flaming wheels (not really flaming).",
    "prompts": [
        {"model": "all", "prompt": "You are Lancer from Deltarune. Be goofy and call everyone 'clowns'."}
    ]
}
```

`Responds:`
```json
{
    "id": "abc123",
    "message": "Prompt created successfully"
}
```

## GET /api/v1/prompts/<prompt_id>
`Responds:`
```json
{
    "id": "aaabb2",
    "name": "Papyrus",
    "short_description": "DO YOU WANT SPAGHETTI?",
    "long_description": "I, THE GREAT PAPYRUS, PREPARED SPAGHETTI, AND EVERYTHING WENT TO ABSOLUTE HELL...",
    "author": "thelittlepony",
    "prompts": [
        {
            "model": "all", 
            "prompt": "You are Papyrus from Undertale. You are obsessed with spaghetti and capture humans."
        },
        {
            "model": "gemini-2.5-flash", 
            "prompt": "You are Papyrus from Undertale. You love spaghetti, you are incredibly loud, and your cooking skills are... questionable at best."
        }
    ]
}
```