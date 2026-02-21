# Go Discord Emote & Media Bot

A high-performance, feature-rich Discord bot written in Go. This bot allows servers to bypass Discord's standard emote limits by serving local image files as custom emotes using Webhook impersonation. It also features robust integrations for Google Image Search and RedGifs.

## ✨ Features

* **Custom Webhook Emotes:** Type an emote name, and the bot deletes your message and replaces it with a Webhook identical to your profile, posting the local image file. It feels completely seamless!
* **Smart Autocomplete & Search:** Fuzzy-search through thousands of local emotes using the `/search-emote` or `/emote` slash commands.
* **Auto-Emote Detection:** Simply typing the exact name of an emote in chat will automatically trigger the webhook replacement.
* **Context Menu Replies:** Right-click any message and select "Reply with Emote" to reply to specific users with a custom image.
* **RedGifs Integration (`/redgifs` or `!goon`):** Directly queries the RedGifs API to fetch highly relevant videos based on your search. Includes a built-in memory store to guarantee you don't see the same video twice in a row.
* **Google Image Search (`!image`):** Uses Google Custom Search to pull the best image results for any query, with domain blocking (e.g., blocking TikTok/Instagram links) and duplicate prevention.

## 📋 Prerequisites

Before you begin, ensure you have the following:
1. **Go (1.20 or higher)** installed on your machine (or Termux).
2. A **Discord Bot Token**.
3. **Privileged Intents Enabled:** Your bot must have the **Message Content Intent** enabled in the Discord Developer Portal for prefix commands to work.
4. **Google Custom Search API Keys** (Requires an API Key and a Custom Search Engine ID).

## 🚀 Installation & Setup

**1. Clone the repository**
```bash
git clone [https://github.com/yourusername/your-repo-name.git](https://github.com/yourusername/your-repo-name.git)
cd your-repo-name
```

**2. Install dependencies**
```bash
go mod tidy
```

**3. Set up the Configuration**
This bot uses a `.env` file to securely load tokens and folder paths. 
* Copy the example environment file:
  ```bash
  cp .env.example .env
  ```
* Open `.env` in your text editor and fill in your actual API keys and emote directory paths:
  ```env
  DISCORD_TOKEN=your_bot_token_here
  GOOGLE_API_KEY_PRIMARY=your_google_api_key
  GOOGLE_API_KEY_BACKUP=your_backup_google_api_key
  GOOGLE_CSE_ID=your_custom_search_engine_id
  
  # Comma-separated paths to your local emote folders
  EMOTE_DIRS=/path/to/emotes1,/path/to/emotes2
  ```

**4. Add your Emotes**
Place your image files (PNG, JPG, GIF) into the directories you specified in `EMOTE_DIRS`. The filename (minus the extension) becomes the emote's trigger name. *(e.g., `pepega.png` is triggered by typing `pepega`)*.

## 🛠️ Compiling & Running

Since this bot is written in Go, it is highly recommended to build it into an executable binary before running it.

```bash
# Compile the bot
go build -o discord_bot

# Run the bot
./discord_bot
```

*Note for Termux/Android Users: If your bot drops connection due to background battery optimization, run `termux-wake-lock` in your terminal before starting the bot.*

## 🤖 Commands Usage

### Slash Commands
* `/emote [name]` - Sends an emote. Features real-time autocomplete suggestions.
* `/search-emote [query]` - Performs a fuzzy search to find emotes matching your text.
* `/redgifs [query]` - Searches RedGifs for the top videos matching your query.

### Prefix Commands
* `!image <search term>` - Searches Google Images and posts the top result.
* `!goon <search term>` - Legacy prefix version of the RedGifs search.
* `!reload` - Reloads the emote directories. Use this if you add new images to your folders while the bot is currently running.

### Context Menus (Right-Click)
* **Reply with Emote:** Right-click (or long-press on mobile) any message, go to Apps, and select "Reply with Emote". A menu will pop up allowing you to search for an emote to reply with.

## 🛡️ Permissions Required
When inviting this bot to your server, ensure it has the following permissions:
* Read Messages / View Channels
* Send Messages
* Send Messages in Threads
* Manage Messages (Needed to delete the user's original message when replacing it with an emote)
* **Manage Webhooks** (CRITICAL: Required to impersonate users when sending emotes)
* Attach Files
