const targets = {
    vulnerable: {
        base: "http://localhost:18080",
        health: document.getElementById("vulnerable-health-response"),
        response: document.getElementById("vulnerable-response"),
    },
    protected: {
        base: "http://localhost:18081",
        health: document.getElementById("protected-health-response"),
        response: document.getElementById("protected-response"),
    },
};

async function fetchJson(url) {
    const response = await fetch(url);
    const data = await response.json();
    return { response, data };
}

document.querySelectorAll("[data-health]").forEach((button) => {
    button.addEventListener("click", async () => {
        const key = button.dataset.health;
        button.disabled = true;
        try {
            const { data } = await fetchJson(`${targets[key].base}/health`);
            targets[key].health.textContent = JSON.stringify(data, null, 2);
        } catch (error) {
            targets[key].health.textContent = JSON.stringify({ error: error.message }, null, 2);
        } finally {
            button.disabled = false;
        }
    });
});

document.querySelectorAll("[data-request]").forEach((button) => {
    button.addEventListener("click", async () => {
        const key = button.dataset.request;
        button.disabled = true;
        try {
            const { response, data } = await fetchJson(`${targets[key].base}/`);
            targets[key].response.textContent = JSON.stringify({
                status: response.status,
                ...data,
            }, null, 2);
        } catch (error) {
            targets[key].response.textContent = JSON.stringify({ error: error.message }, null, 2);
        } finally {
            button.disabled = false;
        }
    });
});
