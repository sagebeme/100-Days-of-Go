# Working with AI while you learn

AI tools can explain an error at midnight when nobody else is awake. They can also do the day's work for you, and then you've learned nothing. This page is about getting the first without the second. You don't need any AI tool for this course, and you never need to pay for one.

## Try it yourself first

Write your own answer, run the tests and read the error before you ask anything. Give it a real go, 20 minutes or so.

There's some evidence for this. In [a study by Anthropic](https://www.anthropic.com/research/AI-assistance-coding-skills), the company that makes Claude, 52 mostly junior developers learned a Python library that was new to them. Those with an AI helper averaged about 50% on a quiz afterwards; those who coded by hand averaged about 67%. The biggest gap was in finding bugs. How people used the AI mattered too: those who asked it to explain things tended to score higher than those who let it do the work.

Don't read too much into it. It was a small study of one library, the quiz came straight after the task, and the authors say it doesn't prove that asking for explanations caused the better scores.

## What to ask

Say which day you're on, paste your own code and the exact error, and say what you've tried.

| Ask this | Because |
|---|---|
| "Explain this error in simple words, but don't fix it: `declared and not used: extra`" | you'll meet the same error again |
| "My Day 3 fare is wrong for one test. Give me one hint, not the answer." | you still do the thinking |
| "Here's my Day 17 code. The tests pass. What did I miss?" | it's feedback on work you did |
| "Quiz me on slices and maps, one question at a time. Wait for my answer." | you find out what you don't know |
| "What's the difference between `%v` and `%w`? Show me an example that isn't from my exercise." | you learn the idea, then use it yourself |

These cheat you out of the learning:

- "Write Day 12 for me." You'll have the code and none of the skill.
- "Fix this" with an error pasted under it, again and again until the tests go green.
- "Change the test so it passes." The test is the spec.
- "Solve this kata." The katas prepare you for timed tests, where you'll be alone.

[Day 99](../phase-8-portfolio/day-099-mock-interview/), the mock interview, is done without AI. So are its rehearsals: do the katas without it too.

## The tools

Checked on 29 December 2026. Plans change often, so open the official page before you sign up or pay.

| Tool | What it is | Free or paid? |
|---|---|---|
| A chat app, such as [ChatGPT](https://chatgpt.com/) or [Claude](https://claude.ai/) | A website or phone app. You paste in code and ask questions. | Both have a free plan with limits. This is enough for the whole course. |
| [Claude Code](https://code.claude.com/docs/en/setup) | An assistant that reads and changes files in your project and runs commands. | Paid. It needs a paid Claude plan or a Console account (pay for what you use). The free Claude plan doesn't include it. |
| [Codex](https://help.openai.com/en/articles/11369540-using-codex-with-your-chatgpt-plan) | OpenAI's version of the same idea. | Included with free ChatGPT, with limits. OpenAI's pages don't agree on whether that covers the terminal version (the CLI): the help page doesn't exclude it, but the [pricing page](https://learn.chatgpt.com/docs/pricing) lists only the desktop app under Free. |
| [GitHub Copilot](https://docs.github.com/en/copilot/get-started/plans) | Suggests code as you type in your editor, and has a chat. | Has a limited free plan, and a [free plan for verified students](https://docs.github.com/en/copilot/how-tos/copilot-on-github/set-up-copilot/enable-copilot/set-up-for-students). |
| [OpenCode](https://opencode.ai/docs/) | An open-source assistant for your terminal, desktop or browser. | The tool is free. You connect it to an AI model you choose, and that model may cost money. |

Two settings are made for learners. ChatGPT has a [study mode](https://help.openai.com/en/articles/11780217-using-study-mode-in-chatgpt) that asks you questions instead of only giving the answer. Claude Code has a ["Learning" output style](https://code.claude.com/docs/en/output-styles#learning) that leaves small pieces of code for you to write: type `/output-style learning`. It still writes the rest, so save it for your own projects.

If your editor suggests whole lines as you type, turn that off while you do a day's exercise.

## The AGENTS.md file in this repo

[AGENTS.md](../AGENTS.md) asks AI tools to act as your tutor here: one hint at a time, no opening `solution/`, no changing tests. Coding tools such as Codex and OpenCode look for a file with that name, and `CLAUDE.md` passes it to Claude Code. A chat app on a website can't see it, so paste its text in at the start of a chat.

It's a request, not a lock. A tool may ignore it, and if you push for the answer you'll probably get it. The person protecting your learning is you.

## What never to paste

What you paste goes to someone else's computer. Never paste:

- passwords, PINs, API keys or tokens
- your `.env` file, or an error message or log with a key in it
- other people's data: names, phone numbers, ID numbers, M-Pesa statements
- code from work, unless your employer has said yes

Use made-up values, like the ones in `.env.example`. If you've pasted a real key, replace it with a new one straight away ([how](env-and-config.md)). A tool that works inside your folder may read `.env` by itself, so keep only practice values in it.

## Check its work

AI can be wrong and sound certain. Before you keep anything it wrote:

1. **Read every line.** If you can't explain a line out loud, ask about it, or delete it and write your own.
2. **Run the tests**, then try an input of your own. Passing tests only cover what somebody thought of.
3. **Look for things that don't exist.** AI sometimes makes up functions and packages. Look up functions with `go doc`, for example `go doc strings.Cut`. Find a new package on [pkg.go.dev](https://pkg.go.dev/) before you `go get` it, and ask whether the standard library already does the job.
4. **Keep changes small.** Ask for one thing at a time, read `git diff`, and undo anything you didn't ask for.
5. **Hold it to the same rules as your own code**: [How we write code in this course](coding-rules.md).

[Day 97](../phase-8-portfolio/day-097-fix-an-open-source-issue/#review-a-fix-you-didnt-write) is practice for this: you review a fix that passes every test and is still wrong.
