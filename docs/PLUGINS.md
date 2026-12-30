# Plugins

Six plugins come with Monita. Open **Plugins**, choose one, fill in its settings and select **Save and turn on**. The plugin then gets its own channel. You can also still install your own plugins.

Uptime, Certificates and domains, Docker watch and AdGuard Cluster Manager connect to other machines from your server, so only administrators can use them.

Messages with priority 8 or higher appear under "needs you". Each plugin lets you change the priority of problems.

## Uptime

Checks web addresses (`https://example.com`) and ports (`192.168.0.10:22`). A web address works when it answers without an error. A page that asks you to sign in (HTTP 401 or 403) counts as working.

You are told after 2 failed checks in a row, once per outage. If several services go down in the same check, you get one message.

## Certificates and domains

Reads the certificate of each server, and asks the registry of each domain name when it runs out. You get one message at 30, 14, 7, 3 and 1 days, and one when it has run out.

Some registries do not publish expiry dates. The status on the plugin's page tells you if that is the case.

## Docker watch

Monita has to reach Docker. There are two ways:

- **Docker's own socket.** Add this to the `docker run` command of Monita:

  ```
  -v /var/run/docker.sock:/var/run/docker.sock
  ```

  Whoever controls Monita then also controls Docker on that machine. Adding `:ro` does not change that.

- **A socket proxy**, which can limit Monita to reading:

  ```
  docker network create monita-docker
  docker run -d --name monita-docker-proxy --restart unless-stopped --network monita-docker \
    -v /var/run/docker.sock:/var/run/docker.sock \
    -e CONTAINERS=1 -e IMAGES=1 -e DISTRIBUTION=1 -e POST=0 tecnativa/docker-socket-proxy
  docker network connect monita-docker <your Monita container>
  ```

  Then enter `tcp://monita-docker-proxy:2375` as the Docker address.

Only containers that Docker starts again by itself are watched. Builds and one-time jobs are left out unless you include them. Image updates are looked up twice a day. Images built on the server itself have no registry to compare with.

## Weather Wire Network

Enter counties with their state, like `Walker, AL`. Extreme alerts always have priority 10. If alerts stop coming in for about 10 minutes, Monita tells you.

Use it next to your weather radio and phone alerts, not instead of them.

To use another Weather Wire Network site, start Monita with `MONITA_WEATHERWIRE_URL=https://your-site`.

## AdGuard Cluster Manager

1. In AdGuard Cluster Manager, add a notification channel of the type **Webhook**.
2. Paste the private address from the plugin's page as its URL.
3. Make up a secret and enter the same one in both places. Monita then refuses events that are not signed with it.

If you also enter the addresses of your nodes, Monita tells you when none of them answers.

## Repo Depot

1. In Repo Depot, open **Settings**, then **Notifications**.
2. Paste the private address from the plugin's page as the webhook, and choose the **JSON** format.
3. Send a test from there.

Repo Depot does not sign its messages, so keep the private address to yourself.
