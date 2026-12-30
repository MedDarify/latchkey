# Latchkey

Homes to rent across Morocco: riads, sea houses, desert camps and mountain cabins. Guests find a home, pay it together with
friends and open the door with a code that changes every five minutes. Hosts see how many people look for a night and get a
better price for it. The idea starts from Airbnb. The name, the look, the texts and nine extra features are Latchkey’s own.

![The first page: one door for each town](docs/screens/home.webp)

It runs on one computer in two ways: with one Docker Compose command, or in a real Kubernetes cluster with Terraform, Ansible,
Jenkins and Argo CD. It is a practice project. The homes and people are made up, and no card is ever charged.

## Tech stack

**Front end**, in `frontend/`. Six animated parts come from [React Bits](https://reactbits.dev).

<table>
  <tr>
    <td align="center" valign="top" width="120"><a href="https://nextjs.org"><img src="docs/logos/nextjs.svg" width="64" height="64" alt="" /></a><br /><b>Next.js</b><br />16</td>
    <td align="center" valign="top" width="120"><a href="https://react.dev"><img src="docs/logos/react.svg" width="64" height="64" alt="" /></a><br /><b>React</b><br />19</td>
    <td align="center" valign="top" width="120"><a href="https://www.typescriptlang.org"><img src="docs/logos/typescript.svg" width="64" height="64" alt="" /></a><br /><b>TypeScript</b><br />5</td>
    <td align="center" valign="top" width="120"><a href="https://tailwindcss.com"><img src="docs/logos/tailwind-css.svg" width="64" height="64" alt="" /></a><br /><b>Tailwind CSS</b><br />4</td>
    <td align="center" valign="top" width="120"><a href="https://ui.shadcn.com"><img src="docs/logos/shadcn-ui.svg" width="64" height="64" alt="" /></a><br /><b>shadcn/ui</b><br />components</td>
    <td align="center" valign="top" width="120"><a href="https://redux-toolkit.js.org/rtk-query/overview"><img src="docs/logos/redux.svg" width="64" height="64" alt="" /></a><br /><b>RTK Query</b><br />Redux Toolkit 2</td>
  </tr>
  <tr>
    <td align="center" valign="top" width="120"><a href="https://motion.dev"><img src="docs/logos/motion.svg" width="64" height="64" alt="" /></a><br /><b>Motion</b><br />for React Bits</td>
    <td align="center" valign="top" width="120"><a href="https://maplibre.org"><img src="docs/logos/maplibre.svg" width="64" height="64" alt="" /></a><br /><b>MapLibre</b><br />the map</td>
    <td align="center" valign="top" width="120"><a href="https://recharts.org"><img src="docs/logos/recharts.svg" width="64" height="64" alt="" /></a><br /><b>Recharts</b><br />3, shadcn charts</td>
    <td align="center" valign="top" width="120"><a href="https://vitest.dev"><img src="docs/logos/vitest.svg" width="64" height="64" alt="" /></a><br /><b>Vitest</b><br />5</td>
  </tr>
</table>

**Back end**, in `backend/`

<table>
  <tr>
    <td align="center" valign="top" width="120"><a href="https://go.dev"><img src="docs/logos/go.svg" width="64" height="64" alt="" /></a><br /><b>Go</b><br />1.27</td>
    <td align="center" valign="top" width="120"><a href="https://gin-gonic.com"><img src="docs/logos/gin.svg" width="64" height="64" alt="" /></a><br /><b>Gin</b><br />the web API</td>
    <td align="center" valign="top" width="120"><a href="https://kafka.apache.org"><img src="docs/logos/kafka.svg" width="64" height="64" alt="" /></a><br /><b>Kafka</b><br />4.4, between services</td>
    <td align="center" valign="top" width="120"><a href="https://www.postgresql.org"><img src="docs/logos/postgresql.svg" width="64" height="64" alt="" /></a><br /><b>PostgreSQL</b><br />17, pgx and goose</td>
    <td align="center" valign="top" width="120"><a href="https://swagger.io"><img src="docs/logos/swagger.svg" width="64" height="64" alt="" /></a><br /><b>Swagger</b><br />API docs</td>
    <td align="center" valign="top" width="120"><a href="https://opentelemetry.io"><img src="docs/logos/opentelemetry.svg" width="64" height="64" alt="" /></a><br /><b>OpenTelemetry</b><br />traces</td>
  </tr>
  <tr>
    <td align="center" valign="top" width="120"><a href="https://www.jaegertracing.io"><img src="docs/logos/jaeger.svg" width="64" height="64" alt="" /></a><br /><b>Jaeger</b><br />shows the traces</td>
    <td align="center" valign="top" width="120"><a href="https://prometheus.io"><img src="docs/logos/prometheus.svg" width="64" height="64" alt="" /></a><br /><b>Prometheus</b><br />metrics</td>
  </tr>
</table>

**Running it**, in `deploy/` and `ci/`

<table>
  <tr>
    <td align="center" valign="top" width="120"><a href="https://www.docker.com"><img src="docs/logos/docker.svg" width="64" height="64" alt="" /></a><br /><b>Docker</b><br />Compose</td>
    <td align="center" valign="top" width="120"><a href="https://kubernetes.io"><img src="docs/logos/kubernetes.svg" width="64" height="64" alt="" /></a><br /><b>Kubernetes</b><br />1.37, with kind</td>
    <td align="center" valign="top" width="120"><a href="https://helm.sh"><img src="docs/logos/helm.svg" width="64" height="64" alt="" /></a><br /><b>Helm</b><br />one chart</td>
    <td align="center" valign="top" width="120"><a href="https://www.terraform.io"><img src="docs/logos/terraform.svg" width="64" height="64" alt="" /></a><br /><b>Terraform</b><br />makes the cluster</td>
    <td align="center" valign="top" width="120"><a href="https://www.ansible.com"><img src="docs/logos/ansible.svg" width="64" height="64" alt="" /></a><br /><b>Ansible</b><br />starts everything</td>
    <td align="center" valign="top" width="120"><a href="https://argo-cd.readthedocs.io"><img src="docs/logos/argocd.svg" width="64" height="64" alt="" /></a><br /><b>Argo CD</b><br />3.6, deploys from git</td>
  </tr>
  <tr>
    <td align="center" valign="top" width="120"><a href="https://www.jenkins.io"><img src="docs/logos/jenkins.svg" width="64" height="64" alt="" /></a><br /><b>Jenkins</b><br />pipeline</td>
  </tr>
</table>

## Start

You need Docker and Node.js.

```sh
node ci/env.mjs                 # writes .env with secrets of its own
docker compose up -d --build
```

Open <http://localhost:3900>. The first start fills in 26 homes with a year of guests. Everyone signs in with
`latchkey-demo` (`SAMPLE_PASSWORD` in `.env`).

| Sign in as | Who it is | Look at |
| --- | --- | --- |
| `sara@latchkey.test` | A guest who is in Marrakech right now | **Trips**: open a door, split a bill, vote in a list |
| `adam@latchkey.test` | A friend of Sara | Book something of your own |
| `youssef@latchkey.test` | A host with four homes | **Hosting**: money, prices, calendar, a guest who waits for an answer |

To pay, use the card `4242 4242 4242 4242` with any later date and any code. `4000 0000 0000 0002` is refused.

| Address | What it is |
| --- | --- |
| <http://localhost:3900> | Latchkey |
| <http://localhost:5100/api/docs> | Swagger |
| <http://localhost:16691> | Jaeger, the way of a request through all services |
| <http://localhost:8094> | Kafka UI, when started: `docker compose --profile tools up -d kafka-ui` |

## Nine things that are different

1. **Pay together.** Split the price with friends. Each one pays a part with a link, without an account. The home is held for 24 hours, and booked when the last part is paid.
2. **The key.** During the stay your phone shows a door code that changes every five minutes. Send a key to a friend, or take it back. The host sees who opened the door.
3. **Next in line.** Somebody has your dates? Stand in line. When they cancel, the nights are held for you for two hours.
4. **Measured, not promised.** Wifi speed, noise at night, steps to the bed and minutes to the market. Guests confirm the numbers, and you can filter by them.
5. **The whole price from the start**, and the cheaper days close to yours.
6. **Better prices for hosts.** Every search goes through Kafka. When many people look for a night, the host gets a better price and takes it with one press.
7. **Choose together.** Share a list, and friends vote for a home.
8. **Say it in your words.** “A quiet riad in Fes for four with a terrace, under 1200” becomes filters. Written rules do this, no AI.
9. **Ask the home.** “Is there parking?” is answered at once from what the page knows. If it does not know, the question goes to the host.

| | |
| --- | --- |
| ![A home with its measured facts](docs/screens/stay.webp) | ![Search with the map](docs/screens/search.webp) |
| ![The key on a phone changes every five minutes](docs/screens/key.webp) | ![A trip as a ticket](docs/screens/trip.webp) |

## How it works

```mermaid
flowchart LR
  B([Browser]) --> W[Next.js] -->|/api| G[gateway]
  G --> P[people] & H[homes] & T[trips] & M[money] & O[post] & D[demand]
  P & H & T & M & O & D <--> K{{Kafka}}
  K -->|news for open pages| G
```

| Service | Its job |
| --- | --- |
| `gateway` | The only one browsers reach. Checks the sign-in, slows down who asks too fast, sends live news to open pages. |
| `people` | Accounts and sign-in |
| `homes` | Homes, photos, search, reviews, shared lists, the words of a wish |
| `trips` | The calendar, bookings, the waiting line, keys and doors |
| `money` | Bills, parts, refunds, what a host earns. It keeps only the last four digits of a card. |
| `post` | Messages, notices, answers about a home |
| `demand` | Counts searches and works out better prices |

All seven are one Go program. `SERVICE` says which one starts. Each has a database of its own and learns what it needs from
the others over Kafka, so one service can be down and the rest goes on.

One booking, step by step:

1. `trips` checks the nights inside a transaction. Postgres itself refuses two stays on the same night. The trip is **held**.
2. `money` hears it and writes a bill with one part for each person.
3. Each friend pays. When the last part is there, `money` says so, and `trips` makes it **booked**.
4. Nobody paid in time? `trips` frees the nights, `money` gives back what was paid, and the next in line gets a turn.

### What Kafka is used for here

| Idea | Where |
| --- | --- |
| **Outbox**: a change and its event are saved together, so none gets lost | `backend/internal/kit/bus.go` |
| **Reading twice does no harm**: every reader remembers what it has seen | `Once` in the same folder |
| **Order by key**: everything about one trip goes to one partition | `backend/internal/contract/` |
| **Saga**: a booking goes through `trips` and `money`, and is undone when one step fails | `trips/`, `money/` |
| **Dead letters**: after a few tries a broken event is put aside, the rest goes on | `backend/internal/kit/bus.go` |
| **Live pages**: the gateway follows all topics and tells open pages what changed | `backend/internal/gateway/` |
| **One trace**: OpenTelemetry sends its ids in the headers of each event | Jaeger |

## In Kubernetes

```sh
docker compose stop          # leaves memory for the cluster
deploy/run.sh up             # about ten minutes the first time
```

This needs Docker with 6 GB of memory and nothing else. Terraform, Ansible, Helm and kubectl run in a container.
Everything stays on this computer.

```mermaid
flowchart LR
  A[Ansible] -->|1 starts| R[(Registry)] & G[(Git server)] & J[Jenkins]
  A -->|2 runs| T[Terraform] -->|makes| C[Kubernetes with Argo CD]
  A -->|3 starts the pipeline| J
  J -->|4 images| R
  J -->|5 writes the version| G
  C -->|6 Argo CD follows| G
  C -->|7 fetches images| R
```

| Address | What it is | Sign in |
| --- | --- | --- |
| <http://localhost:3910> | Latchkey in the cluster | as above |
| <http://localhost:8095> | Argo CD | `admin`, `ARGOCD_PASSWORD` in `.env` |
| <http://localhost:8093> | Jenkins | `admin`, `JENKINS_PASSWORD` in `.env` |
| <http://localhost:3901> | Git server with the deployed version | `latchkey`, `GITEA_PASSWORD` in `.env` |

| | |
| --- | --- |
| ![All parts in Argo CD](docs/screens/argocd.webp) | ![The pipeline in Jenkins](docs/screens/jenkins.webp) |

**Bring a change to the cluster:** open the job **latchkey** in Jenkins, press **Build with Parameters** and turn **DEPLOY**
on. Jenkins never touches the cluster. It writes the new version into the git server, and Argo CD brings the cluster there.

| Stage | What it does |
| --- | --- |
| Source | Copies this folder, also what is not committed yet. `.env` stays out. |
| Check images | Builds the images the checks run in |
| Checks | Three at the same time. Go: format, vet, unit tests, and whole journeys on an empty Postgres and Kafka. Web: lint, types, tests. Deployment: Helm, Terraform and Ansible files. |
| Images | Builds both images, tagged with the build number |
| Smoke test | Starts a second copy of the app and books a home with a friend |
| Deploy | Only with **DEPLOY** on. Images to the registry, the version to git, then it waits until the new version answers and books once more. |

**To go back,** undo the last commit in the git server. Argo CD does the rest.

```sh
deploy/run.sh kubectl -n latchkey get pods      # look inside
deploy/run.sh check                             # check all files, change nothing
deploy/run.sh stop                              # pause, "up" starts it again
deploy/run.sh down                              # take the cluster away, with its data
```

What the chart in `deploy/chart/` takes care of:

- **No downtime.** A new pod must be ready before an old one goes. The web app and the gateway always run twice.
- **More pods when it is busy.** The web app, the gateway and `homes` grow by themselves (HPA) and shrink again.
- **Few rights.** No pod runs as root, none may write outside its own folders, and Kubernetes refuses any that asks for more.
- **Closed doors.** Only the web app is open. Network policies let each part talk to its neighbours only: the web app cannot reach the database.
- **Repairs itself.** Change something by hand, and Argo CD puts it back.

**Keep it private.** This Jenkins can control Docker, which is as strong as an administrator. All ports listen on
`localhost` only. On Linux also set `DOCKER_GID` in `.env`.

## Work on the code

You need Node.js 24 and Go 1.27. Keep the back end from Docker and stop the web app: `docker compose stop web`.

```sh
cd frontend && npm install && npm run dev      # http://localhost:3900
```

| Check | How |
| --- | --- |
| Web app: lint, types, tests | `npm run check` in `frontend/` |
| Go: unit tests | `go test ./...` in `backend/` |
| Go: whole journeys | the same with `TEST_POSTGRES=postgres://latchkey:<password>@localhost:5440/`. They use databases and topics of their own and remove them. |
| A running copy | `SITE=http://localhost:3900 node ci/smoke.mjs` |

- `backend/internal/contract/` holds the events. Start reading here.
- `backend/internal/core/` holds rules without a database: prices, refunds, splitting, door codes, words.
- `backend/internal/kit/` holds what all services share: HTTP, database, Kafka.
- `go run ./cmd/types ../frontend/src/lib/types.ts` in `backend/` writes the types of the web app. A test fails when they are old.
- `frontend/src/store/api.ts` holds all RTK Query calls. The live connection tells it which answers are old.
- `frontend/src/features/` holds the pages, `frontend/src/components/door.tsx` the doors.

## More pictures

| | |
| --- | --- |
| ![Home, dark](docs/screens/home-dark.webp) | ![Search, dark](docs/screens/search-dark.webp) |
| ![The host’s day](docs/screens/host.webp) | ![The host’s calendar](docs/screens/calendar.webp) |
| ![A list with votes](docs/screens/list.webp) | ![Messages](docs/screens/messages.webp) |

On a phone:

| | | | |
| --- | --- | --- | --- |
| ![Home](docs/screens/phone-home.webp) | ![A home](docs/screens/phone-stay.webp) | ![The key, dark](docs/screens/phone-key.webp) | ![A ticket](docs/screens/phone-trip.webp) |

## What it does not do

- No real payment, no real lock and no emails. The card form accepts test cards only, and the door is a picture.
- The answers about a home and the words of a wish follow written rules. They know English only.
- The map comes from [OpenFreeMap](https://openfreemap.org) and needs the internet.
- Kafka and Postgres run as one server each. That is right for one computer, not for a real company.
- `docker compose down -v` deletes all data. The next start writes the sample again.

## Credits

- The idea and the order of the pages come from [Airbnb](https://www.airbnb.com). Nothing of its code, pictures, logo or texts is used. This project has nothing to do with that company.
- Photos: [Unsplash](https://unsplash.com). The names of all photographers are in [docs/PHOTOS.md](docs/PHOTOS.md).
- [React Bits](https://reactbits.dev) by David Haz, changed to fit: PulseHeart, PeekRating, SlideCommit, CountUp, TearTicket and TrimRange.
- [shadcn/ui](https://ui.shadcn.com) for the basic parts, typeface [Readex Pro](https://fonts.google.com/specimen/Readex+Pro).
- Map: [MapLibre](https://maplibre.org), [OpenFreeMap](https://openfreemap.org), data from [OpenStreetMap](https://www.openstreetmap.org/copyright).
- Logos belong to their owners. Most come from [Devicon](https://devicon.dev).
