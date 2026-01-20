# Lobster Bot

My personal Discord Bot

## Usage

1. Put your `APP id` and `bot token` to the `.env-example` file, and rename it to `.env`

2. Compile and run:

```shell
# cd to the root of the project
go build ./cmd/lobsterBot/
./lobsterBot
```

## Functionality

1. A chatbot base on Markov Chain, using [badger db](https://github.com/dgraph-io/badger) to store the knowledge learned from chatting with it. If you don't want the bot to learn specific message, use <bot ignore> to ignore the message in Discord.

2. Echo function

3. Random utility slash-commands:
  - Yes or No
  - Yes or No gif
  - Dice
  - Cat
    - image
    - image with text
  - Dog
  - Duck
  - Fox
  - Random animal from cat/dog/duck/fox

