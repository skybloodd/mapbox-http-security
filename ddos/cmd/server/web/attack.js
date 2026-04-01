const attackTarget = document.getElementById("attack-target");
const attackInterval = document.getElementById("attack-interval");
const attackStart = document.getElementById("attack-start");
const attackStop = document.getElementById("attack-stop");
const attackStats = document.getElementById("attack-stats");
const attackLog = document.getElementById("attack-log");

let timer = null;
let total = 0;
let success = 0;
let failed = 0;

function appendLog(line) {
    attackLog.textContent = `${attackLog.textContent}\n${line}`.trim();
    attackLog.scrollTop = attackLog.scrollHeight;
}

function updateStats(target) {
    attackStats.textContent = JSON.stringify({
        target,
        total_requests: total,
        success_requests: success,
        failed_requests: failed,
        running: timer !== null,
    }, null, 2);
}

async function sendAttackRequest(target) {
    const base = target === "protected" ? "http://localhost:18081" : "http://localhost:18080";
    total += 1;

    try {
        const response = await fetch(`${base}/`);
        const data = await response.json();
        if (response.ok) {
            success += 1;
        } else {
            failed += 1;
        }
        appendLog(`#${total} -> ${response.status} ${data.message}`);
    } catch (error) {
        failed += 1;
        appendLog(`#${total} -> network error: ${error.message}`);
    }

    updateStats(target);
}

attackStart.addEventListener("click", () => {
    if (timer !== null) {
        return;
    }

    const target = attackTarget.value;
    const interval = Math.max(1, Number(attackInterval.value) || 10);
    total = 0;
    success = 0;
    failed = 0;
    attackLog.textContent = `HTTP Flood started for ${target}`;
    updateStats(target);

    timer = window.setInterval(() => {
        void sendAttackRequest(target);
    }, interval);
});

attackStop.addEventListener("click", () => {
    if (timer !== null) {
        window.clearInterval(timer);
        timer = null;
        appendLog("Attack stopped.");
        updateStats(attackTarget.value);
    }
});
