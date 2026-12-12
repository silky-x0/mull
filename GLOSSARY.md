# mull

A bring-your-own-AI helper for the Linux desktop: hotkeys that send what you
point at to an AI model and hand the result back.

## Language

**Selection**:
Text the user has highlighted (the primary selection) before pressing a hotkey.
_Avoid_: highlight, input text

**Region**:
A rectangle of the screen the user drags out so mull can read what is inside it.
_Avoid_: area, screenshot, selection, crop

## Backends

**Backend**:
An AI service mull sends work to and falls back across, in order.
_Avoid_: provider, engine, model

**API backend**:
A backend reached over HTTP with the user's API key, such as Groq or OpenRouter.

**CLI backend**:
A backend reached by running another AI tool's command-line program on the user's own login, such as claude or gemini.
_Avoid_: subscription backend
