const attackForm = document.getElementById("attack-form");
const attackStart = document.getElementById("attack-start");
const attackClear = document.getElementById("attack-clear");
const attackTarget = document.getElementById("attack-target");
const attackLogin = document.getElementById("attack-login");
const attackPasswords = document.getElementById("attack-passwords");
const attackMessage = document.getElementById("attack-message");
const attackSummary = document.getElementById("attack-summary");
const attackLog = document.getElementById("attack-log");

function setAttackMessage(text, mode) {
    if (!text) {
        attackMessage.hidden = true;
        attackMessage.className = "message-box";
        attackMessage.textContent = "";
        return;
    }

    attackMessage.hidden = false;
    attackMessage.className = `message-box ${mode}`;
    attackMessage.textContent = text;
}

function updateSummary(status, attempts, foundPassword, result) {
    attackSummary.innerHTML = `
        <div>
            <dt>Статус</dt>
            <dd>${status}</dd>
        </div>
        <div>
            <dt>Спроб виконано</dt>
            <dd>${attempts}</dd>
        </div>
        <div>
            <dt>Знайдений пароль</dt>
            <dd>${foundPassword || "—"}</dd>
        </div>
        <div>
            <dt>Результат</dt>
            <dd>${result}</dd>
        </div>
    `;
}

function appendLog(line) {
    attackLog.textContent = `${attackLog.textContent}\n${line}`.trim();
    attackLog.scrollTop = attackLog.scrollHeight;
}

function validateAttackForm() {
    if (!attackLogin.value.trim()) {
        setAttackMessage("Логін є обов'язковим.", "is-error");
        return false;
    }

    if (!attackPasswords.value.trim()) {
        setAttackMessage("Додайте хоча б один пароль для перебору.", "is-error");
        return false;
    }

    return true;
}

async function startAttack(event) {
    event.preventDefault();

    if (!validateAttackForm()) {
        return;
    }

    const target = attackTarget.value;
    const endpoint = target === "protected" ? "/api/login/protected" : "/api/login/vulnerable";
    const passwords = attackPasswords.value
        .split(/\r?\n/)
        .map((value) => value.trim())
        .filter(Boolean);

    attackStart.disabled = true;
    setAttackMessage("Атака запущена. Перебір триває...", "is-success");
    attackLog.textContent = `Target: ${target}\nEndpoint: ${endpoint}`;
    updateSummary("Виконується", 0, "", "Очікування");

    let attempts = 0;
    let foundPassword = "";
    let resultText = "Пароль не знайдено";

    for (const password of passwords) {
        attempts += 1;
        appendLog(`Try #${attempts}: password="${password}"`);

        try {
            const response = await fetch(endpoint, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                },
                body: JSON.stringify({
                    login: attackLogin.value.trim(),
                    password,
                }),
            });

            const data = await response.json();
            appendLog(`Status ${response.status}: ${data.message || "No message"}`);

            if (response.ok && data.success) {
                foundPassword = password;
                resultText = "Пароль знайдено";
                updateSummary("Завершено", attempts, foundPassword, resultText);
                setAttackMessage(`Brute force успішний. Знайдено пароль: ${password}`, "is-success");
                attackStart.disabled = false;
                return;
            }

            if (response.status === 429 || data.blocked) {
                resultText = "Перебір заблоковано захистом";
                updateSummary("Зупинено", attempts, "", resultText);
                setAttackMessage("Захищений ендпоінт зупинив brute force через ліміт спроб.", "is-error");
                attackStart.disabled = false;
                return;
            }
        } catch (error) {
            appendLog(`Network error: ${error.message}`);
            setAttackMessage(`Не вдалося виконати атаку: ${error.message}`, "is-error");
            updateSummary("Помилка", attempts, "", "Мережевий збій");
            attackStart.disabled = false;
            return;
        }
    }

    updateSummary("Завершено", attempts, foundPassword, resultText);
    setAttackMessage("Список паролів завершився. Пароль не знайдено.", "is-error");
    attackStart.disabled = false;
}

attackForm.addEventListener("submit", startAttack);
attackClear.addEventListener("click", () => {
    attackLog.textContent = "Журнал атаки буде показано тут.";
    updateSummary("Очікує запуску", 0, "", "—");
    setAttackMessage("", "");
});
