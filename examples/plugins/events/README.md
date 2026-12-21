# Upcoming Events: a public endpoint

A sample MissionFlow plugin that lists your upcoming events for your website.
Anyone can call it, with no token.

It lists initiatives of type **Event** with the status **Active** that start in
the next year. It gives out each one's name and dates, and nothing else.

## Trying the plugin

1. Publish this folder as its own git repository and tag it `v1.0.0`.
2. Install it in **Setup › Plugins** by the repository's address.
3. Select **Endpoints** on its row, and turn on **Upcoming events**.
4. Copy the address into this snippet and add it to a page on your website:

```html
<ul id="events"></ul>
<script>
  fetch("https://crm.example.org/api/plugins/eventlist/upcoming?limit=5")
    .then((response) => response.json())
    .then(({ events }) => {
      for (const event of events) {
        const item = document.createElement("li")
        item.textContent = `${event.startDate}: ${event.name}`
        document.getElementById("events").append(item)
      }
    })
</script>
```

`limit` is how many events to list, up to 50. Without it, you get 10.

The [plugins documentation](../../../docs/admin/plugins.md#endpoints) explains
endpoints.
