const healthButton = document.getElementById("health-button");
const healthStatus = document.getElementById("health-status");
const healthResponse = document.getElementById("health-response");

const vulnerableForm = document.getElementById("vulnerable-form");
const protectedForm = document.getElementById("protected-form");
const protectedResetButton = document.getElementById("protected-reset");

const views = {
    vulnerable: {
        form: vulnerableForm,
        endpoint: "/api/login/vulnerable",
        submit: document.getElementById("vulnerable-submit"),
        response: document.getElementById("vulnerable-response"),
        message: document.getElementById("vulnerable-message"),
        fields: {
            login: {
                input: document.getElementById("vulnerable-login"),
                error: document.getElementById("vulnerable-login-error"),
            },
            password: {
                input: document.getElementById("vulnerable-password"),
                error: document.getElementById("vulnerable-password-error"),
            },
        },
    },
    protected: {
        form: protectedForm,
        endpoint: "/api/login/protected",
        submit: document.getElementById("protected-submit"),
        response: document.getElementById("protected-response"),
        message: document.getElementById("protected-message"),
        state: document.getElementById("protected-state"),
        fields: {
            login: {
                input: document.getElementById("protected-login"),
                error: document.getElementById("protected-login-error"),
            },
            password: {
                input: document.getElementById("protected-password"),
                error: document.getElementById("protected-password-error"),
            },
        },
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

function showFieldError(field, message) {
    field.error.textContent = message;
    field.input.setAttribute("aria-invalid", message ? "true" : "false");
}

function validateLoginForm(viewKey) {
    const view = views[viewKey];
    const errors = {
        login: "",
        password: "",
    };

    if (!view.fields.login.input.value.trim()) {
        errors.login = "Логін є обов'язковим полем.";
    }

    if (!view.fields.password.input.value.trim()) {
        errors.password = "Пароль є обов'язковим полем.";
    }

    showFieldError(view.fields.login, errors.login);
    showFieldError(view.fields.password, errors.password);

    return Object.values(errors).every((value) => value === "");
}

function setMessage(target, text, mode) {
    if (!text) {
        target.hidden = true;
        target.className = "message-box";
        target.textContent = "";
        return;
    }

    target.hidden = false;
    target.className = `message-box ${mode}`;
    target.textContent = text;
}

async function sendLogin(viewKey, event) {
    event.preventDefault();

    if (!validateLoginForm(viewKey)) {
        setMessage(views[viewKey].message, "Форма містить помилки. Виправте поля і повторіть спробу.", "is-error");
        return;
    }

    const view = views[viewKey];
    const payload = {
        login: view.fields.login.input.value.trim(),
        password: view.fields.password.input.value.trim(),
    };

    view.submit.disabled = true;
    setMessage(view.message, "Надсилається запит...", "is-success");

    try {
        const response = await fetch(view.endpoint, {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify(payload),
        });

        const data = await response.json();
        view.response.textContent = JSON.stringify(data, null, 2);
        setMessage(view.message, data.message || "Отримано відповідь від сервера.", response.ok ? "is-success" : "is-error");

        if (viewKey === "protected") {
            applyProtectedState(data);
        }
    } catch (error) {
        view.response.textContent = JSON.stringify({ error: error.message }, null, 2);
        setMessage(view.message, `Не вдалося виконати запит: ${error.message}`, "is-error");
    } finally {
        view.submit.disabled = false;
    }
}

function applyProtectedState(data) {
    views.protected.state.innerHTML = `
        <div>
            <dt>Спроб використано</dt>
            <dd>${data.attempts_used ?? 0}</dd>
        </div>
        <div>
            <dt>Спроб залишилось</dt>
            <dd>${data.attempts_remaining ?? 5}</dd>
        </div>
        <div>
            <dt>Стан</dt>
            <dd>${data.blocked ? "Тимчасово заблоковано" : "Не заблоковано"}</dd>
        </div>
        <div>
            <dt>Затримка</dt>
            <dd>${data.delay_ms ? `${(data.delay_ms / 1000).toFixed(1)} с` : "1.2 с"}</dd>
        </div>
    `;
}

async function refreshProtectedState() {
    try {
        const response = await fetch("/api/login/protected/state");
        const data = await response.json();
        if (response.ok) {
            applyProtectedState(data);
        }
    } catch (error) {
        views.protected.response.textContent = JSON.stringify({ error: error.message }, null, 2);
    }
}

async function resetProtectedState() {
    protectedResetButton.disabled = true;

    try {
        const response = await fetch("/api/login/protected/reset", {
            method: "POST",
        });
        const data = await response.json();
        views.protected.response.textContent = JSON.stringify(data, null, 2);
        setMessage(views.protected.message, data.message || "Стан скинуто.", response.ok ? "is-success" : "is-error");
        await refreshProtectedState();
    } catch (error) {
        views.protected.response.textContent = JSON.stringify({ error: error.message }, null, 2);
        setMessage(views.protected.message, `Не вдалося скинути стан: ${error.message}`, "is-error");
    } finally {
        protectedResetButton.disabled = false;
    }
}

healthButton.addEventListener("click", requestHealth);
vulnerableForm.addEventListener("submit", (event) => sendLogin("vulnerable", event));
protectedForm.addEventListener("submit", (event) => sendLogin("protected", event));
protectedResetButton.addEventListener("click", resetProtectedState);

Object.entries(views).forEach(([viewKey, view]) => {
    Object.values(view.fields).forEach((field) => {
        field.input.addEventListener("input", () => {
            validateLoginForm(viewKey);
            if (!view.message.hidden) {
                setMessage(view.message, "", "");
            }
        });
    });
});

refreshProtectedState();
