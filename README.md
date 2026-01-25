# Learn NATS and JetStream with Go

30 small labs for developers who are new to NATS. They start with a first connection and end with replicated streams,
recovery after a failure and common patterns for distributed systems. Each lab shows one idea, runs on your own computer
and has a short summary.

Created by Asura Codes with the support of AI tools.

## Labs

| Topic | Lab | What it shows |
|---|---|---|
| Basics | [1](lab1/summary.md) | Start a server and connect |
|  | [2](lab2/summary.md) | Publish and subscribe |
|  | [3](lab3/summary.md) | Store messages and skip duplicates |
|  | [4](lab4/summary.md) | Share work between workers |
| Storage | [5](lab5/summary.md) | Change settings while a program runs |
|  | [6](lab6/summary.md) | Store files |
|  | [16](lab16/summary.md) | Read from a copy |
| Services and access | [7](lab7/summary.md) | Build a small service |
|  | [8](lab8/summary.md) | Users and permissions |
|  | [18](lab18/summary.md) | Users without a password list |
|  | [21](lab21/summary.md) | Share a service between accounts |
| Several servers | [9](lab9/summary.md) | Survive the loss of a server |
|  | [10](lab10/summary.md) | Connect two regions |
|  | [11](lab11/summary.md) | A device that works offline |
|  | [12](lab12/summary.md) | Choose a leader |
|  | [13](lab13/summary.md) | Collect data from branches |
| Monitoring and encryption | [14](lab14/summary.md) | Watch the server |
|  | [15](lab15/summary.md) | Encrypt the connection |
|  | [24](lab24/summary.md) | Follow an order through two programs |
| Other ways to connect | [17](lab17/summary.md) | A server inside your program |
|  | [19](lab19/summary.md) | Receive MQTT messages |
|  | [23](lab23/summary.md) | NATS in the browser |
| Reliability | [22](lab22/summary.md) | Copy a stream to three servers |
|  | [27](lab27/summary.md) | Divide data between servers |
|  | [28](lab28/summary.md) | Continue at a second site |
|  | [30](lab30/summary.md) | Send again without a duplicate |
| Patterns | [20](lab20/summary.md) | Calculate a balance from events |
|  | [25](lab25/summary.md) | Save data and event together |
|  | [26](lab26/summary.md) | Undo a booking that failed halfway |
|  | [29](lab29/summary.md) | Create resources for new customers |

Start with labs 1 to 4. After that you can choose what interests you.

## Requirements

- Windows 10 or 11
- [Go](https://go.dev/dl/) 1.25 or later
- [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/). It must be running before you start a lab.
- [PowerShell 7](https://learn.microsoft.com/powershell/scripting/install/install-powershell-on-windows). The command is
  `pwsh`; the older `powershell` does not run the labs.

You should be able to read simple Go code. You do not need to know NATS.

## Run a lab

```powershell
git clone https://github.com/Asura-Codes/nats-jetstream-laboratory.git
cd nats-jetstream-laboratory/lab1
./run.ps1
```

The script builds the programs, starts the server, shows what happens and cleans up, also when you press Ctrl+C. The first
run takes longer, because it downloads the server and the Go modules. Lab 23 has a web page and runs until you press
Ctrl+C.

The labs use NATS 2.12.3 and were tested on Windows 11 with Docker Desktop.

## Use Visual Studio Code

Open the folder of the repository and install the recommended extensions. *Terminal > Run Task* shows one task per lab,
for example `Lab 01: Run`.

To go through a program step by step:

1. Start the server: `docker compose up -d` in the folder of the lab.
2. Open the `main.go` of the program and click left of a line number to set a breakpoint.
3. Press F5. If a message says that `dlv` is not available, click *Install*, wait and press F5 again. `dlv` is the debugger
   for Go. The output appears in the *Debug Console*.
4. At the end, run `docker compose down -v`.

## Questions

**Where is the output of the programs that run in the background?** In the folder `out` of the lab, until the next run.

**A lab says "Port 4222 is in use".** Another lab or program uses it. `docker ps` shows running containers. Go to the
folder of the other lab and run `docker compose down -v`.

**PowerShell says that `run.ps1` is not digitally signed.** This happens if you downloaded a ZIP file. Run
`Get-ChildItem -Recurse | Unblock-File` in the folder of the repository, or use `git clone`.

**A lab says "Not as expected".** After you changed the code, this can be the point of the exercise. Without a change, run
the lab again and compare the output with its summary.

**Can I use another version of NATS?** Yes, change `image` in `docker-compose.yml`. The output can differ.

**How do I start my own project?** Copy the folder of the lab that is closest to your idea, together with `lab.ps1` from the
main folder. Change the module name in `go.mod`.

**How do I remove everything?** Delete the folder. `docker image rm nats:2.12.3 jaegertracing/jaeger:2.13.0` removes the
images.

## Learn with an AI teacher

Open the repository in a coding agent and write "teach me". [AGENTS.md](AGENTS.md) tells the agent to act as a teacher:
it asks what you expect, lets you run the lab, gives you an exercise and helps with hints instead of solutions.

`AGENTS.md` is an open format that many coding agents read. If yours does not, write "read AGENTS.md and teach me". An
agent can make mistakes; the output on your computer is what counts.

The labs work without an agent too.

## Good to know

- Most labs use port 4222. Run one lab at a time.
- The servers accept connections from your network, most of them without a password. Use the labs only in a network you
  trust.
- User names and passwords in this repository are examples. Labs 15, 18 and 21 create new keys in every run.
- The labs show ideas. They are not ready for production; the notes in each summary name the limits.

## Licence

[MIT](LICENSE)
