# Config Component Library

This directory contains reusable components used by the instance and default configuration editors (both wizard and detail views) to edit complex configuration fields.

## Key Components

- **StringListEditor**: For managing arrays of strings.
- **KeyValueEditor**: For managing key-value pairs (maps).
- **CronDanmuEditor**: Specialized editor for scheduled barrage/danmu tasks.
- **WelcomeByTimeEditor**: Configures time-based welcome messages.
- **ChatGPTConfigEditor**: Editor for OpenAI/ChatGPT integration settings.
- **GiftThanksEditor**: Configures automated gift thank-you messages.

## Guardrails

Advanced or low-frequency configuration fields that do not have dedicated UI components remain editable via the raw JSON editor.
