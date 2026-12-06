---
name: make-bot-ui
description: "Cursor Automation webhook UIs are not portable to Devin. This skill reports the feature as skipped rather than creating incompatible Cursor routines."
triggers:
  - user
model: swe
---

# Make bot UI

This workflow depended on Cursor Automations, Cursor webhook routines, `update_state`, api2.cursor.sh webhook URLs, and Cursor secret-request cards. Those capabilities are not available to a local Devin plugin, so the original implementation is skipped in this adaptation.

Do not create the Cursor routine, do not ask for a Cursor sender key, and do not invent a replacement automation. Tell the user:

`Skipped in Devin: make-bot-ui. Cursor Automations, webhook routines, and secret-request cards are not available.`

If the user still wants a local UI, you can build an ordinary local web page or dashboard that performs an explicitly requested local action, but that is a different feature and needs a new brief from the user.
