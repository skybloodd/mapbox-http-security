const healthButton = document.getElementById("health-button");
const healthStatus = document.getElementById("health-status");
const healthResponse = document.getElementById("health-response");

const routeForm = document.getElementById("route-form");
const routeSubmit = document.getElementById("route-submit");
const routeMessage = document.getElementById("route-message");
const routeResponse = document.getElementById("route-response");
const routeSummary = document.getElementById("route-summary");
const routeLocations = document.getElementById("route-locations");
const routeAlternatives = document.getElementById("route-alternatives");

const fields = {
    from: {
        input: document.getElementById("from"),
        error: document.getElementById("from-error"),
    },
    to: {
        input: document.getElementById("to"),
        error: document.getElementById("to-error"),
    },
};

function setHealthState(text, mode) {
    healthStatus.classList.remove("is-ok", "is-error");
    if (mode) {
        healthStatus.classList.add(mode);
    }

    healthStatus.lastElementChild.textContent = text;
}

async function requestHealth() {
    healthButton.disabled = true;
    setHealthState("Виконується запит...", "");

    try {
        const response = await fetch("/health");
        const payload = await response.json();

        healthResponse.textContent = JSON.stringify(payload, null, 2);

        if (!response.ok) {
            throw new Error(payload.error || "Сервер повернув помилку");
        }

        setHealthState("Сервер доступний", "is-ok");
    } catch (error) {
        healthResponse.textContent = JSON.stringify({ error: error.message }, null, 2);
        setHealthState("Помилка під час перевірки сервера", "is-error");
    } finally {
        healthButton.disabled = false;
    }
}

function isCoordinateCandidate(value) {
    return value.includes(",");
}

function validateTextField(value, fieldLabel) {
    const trimmed = value.trim();
    if (!trimmed) {
        return `${fieldLabel} є обов'язковим полем.`;
    }

    if (isCoordinateCandidate(trimmed)) {
        const parts = trimmed.split(",");
        if (parts.length !== 2) {
            return `${fieldLabel}: координати мають бути у форматі "широта, довгота".`;
        }

        const latitude = Number(parts[0].trim());
        const longitude = Number(parts[1].trim());

        if (Number.isNaN(latitude) || Number.isNaN(longitude)) {
            return `${fieldLabel}: координати повинні бути числами.`;
        }

        if (latitude < -90 || latitude > 90) {
            return `${fieldLabel}: широта має бути в межах від -90 до 90.`;
        }

        if (longitude < -180 || longitude > 180) {
            return `${fieldLabel}: довгота має бути в межах від -180 до 180.`;
        }
    }

    return "";
}

function showFieldError(field, message) {
    field.error.textContent = message;
    field.input.setAttribute("aria-invalid", message ? "true" : "false");
}

function validateForm() {
    const errors = {
        from: validateTextField(fields.from.input.value, 'Поле "Звідки"'),
        to: validateTextField(fields.to.input.value, 'Поле "Куди"'),
    };

    showFieldError(fields.from, errors.from);
    showFieldError(fields.to, errors.to);

    return {
        isValid: Object.values(errors).every((value) => value === ""),
        errors,
    };
}

function setRouteMessage(text, mode) {
    if (!text) {
        routeMessage.hidden = true;
        routeMessage.className = "message-box";
        routeMessage.textContent = "";
        return;
    }

    routeMessage.hidden = false;
    routeMessage.className = `message-box ${mode}`;
    routeMessage.textContent = text;
}

function formatLocationBlock(title, data) {
    if (!data) {
        return `
            <div class="location-box">
                <h4>${title}</h4>
                <p>—</p>
            </div>
        `;
    }

    return `
        <div class="location-box">
            <h4>${title}</h4>
            <p><strong>Ввід:</strong> ${escapeHtml(data.input)}</p>
            <p><strong>Обрано:</strong> ${escapeHtml(data.resolved.place_name)}</p>
            <p><strong>Координати:</strong> ${data.resolved.latitude.toFixed(6)}, ${data.resolved.longitude.toFixed(6)}</p>
        </div>
    `;
}

function formatAlternatives(title, alternatives) {
    if (!Array.isArray(alternatives) || alternatives.length === 0) {
        return `
            <div class="alt-box">
                <h4>${title}</h4>
                <p>Для цієї точки альтернатив немає або були введені координати.</p>
            </div>
        `;
    }

    const items = alternatives
        .map((item) => {
            return `<li><strong>#${item.index}</strong> ${escapeHtml(item.place_name)}<br>${item.latitude.toFixed(6)}, ${item.longitude.toFixed(6)}</li>`;
        })
        .join("");

    return `
        <div class="alt-box">
            <h4>${title}</h4>
            <ul>${items}</ul>
        </div>
    `;
}

function updateRouteResult(payload) {
    routeSummary.innerHTML = `
        <div>
            <dt>Статус</dt>
            <dd>Маршрут побудовано</dd>
        </div>
        <div>
            <dt>Відстань</dt>
            <dd>${payload.distance_km.toFixed(2)} км</dd>
        </div>
        <div>
            <dt>Тривалість</dt>
            <dd>${payload.duration_min.toFixed(1)} хв / ${payload.duration_hours.toFixed(2)} год</dd>
        </div>
        <div>
            <dt>Карта</dt>
            <dd><a href="${payload.map_url}" target="_blank" rel="noreferrer">Відкрити Mapbox</a></dd>
        </div>
    `;

    routeLocations.innerHTML = `
        ${formatLocationBlock("Звідки", payload.from)}
        ${formatLocationBlock("Куди", payload.to)}
    `;

    routeAlternatives.innerHTML = `
        ${formatAlternatives('Для точки "Звідки"', payload.from.alternatives)}
        ${formatAlternatives('Для точки "Куди"', payload.to.alternatives)}
    `;

    routeResponse.textContent = JSON.stringify(payload, null, 2);
}

function resetRouteResult() {
    setRouteMessage("", "");
    routeResponse.textContent = "Тут буде показано JSON від сервера.";
    routeSummary.innerHTML = `
        <div>
            <dt>Статус</dt>
            <dd>Очікується відправка форми</dd>
        </div>
        <div>
            <dt>Відстань</dt>
            <dd>—</dd>
        </div>
        <div>
            <dt>Тривалість</dt>
            <dd>—</dd>
        </div>
        <div>
            <dt>Карта</dt>
            <dd>—</dd>
        </div>
    `;
    routeLocations.innerHTML = `
        <div class="location-box">
            <h4>Звідки</h4>
            <p>—</p>
        </div>
        <div class="location-box">
            <h4>Куди</h4>
            <p>—</p>
        </div>
    `;
    routeAlternatives.innerHTML = `
        <div class="alt-box">
            <h4>Для точки "Звідки"</h4>
            <p>Після успішного запиту тут з'являться варіанти.</p>
        </div>
        <div class="alt-box">
            <h4>Для точки "Куди"</h4>
            <p>Після успішного запиту тут з'являться варіанти.</p>
        </div>
    `;
}

function buildRoutePayload() {
    return {
        from: fields.from.input.value.trim(),
        to: fields.to.input.value.trim(),
    };
}

function escapeHtml(value) {
    return value
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#39;");
}

async function handleRouteSubmit(event) {
    event.preventDefault();

    const { isValid } = validateForm();
    if (!isValid) {
        setRouteMessage("Форма містить помилки. Виправте поля і спробуйте ще раз.", "is-error");
        return;
    }

    const payload = buildRoutePayload();
    routeSubmit.disabled = true;
    setRouteMessage("Маршрут будується...", "is-success");

    try {
        const response = await fetch("/route", {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify(payload),
        });

        const data = await response.json();
        routeResponse.textContent = JSON.stringify(data, null, 2);

        if (!response.ok) {
            const errorText = data.detail || data.details || data.error || "Невідома помилка сервера.";
            setRouteMessage(errorText, "is-error");
            return;
        }

        updateRouteResult(data);
        setRouteMessage("Маршрут успішно побудовано.", "is-success");
    } catch (error) {
        routeResponse.textContent = JSON.stringify({ error: error.message }, null, 2);
        setRouteMessage(`Не вдалося виконати запит: ${error.message}`, "is-error");
    } finally {
        routeSubmit.disabled = false;
    }
}

healthButton.addEventListener("click", requestHealth);
routeForm.addEventListener("submit", handleRouteSubmit);
routeForm.addEventListener("reset", () => {
    window.setTimeout(() => {
        Object.values(fields).forEach((field) => showFieldError(field, ""));
        resetRouteResult();
    }, 0);
});

Object.values(fields).forEach((field) => {
    field.input.addEventListener("input", () => {
        validateForm();
        if (!routeMessage.hidden) {
            setRouteMessage("", "");
        }
    });
});
