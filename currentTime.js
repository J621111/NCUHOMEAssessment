function formatTime(time) {
    let hours = String(time.getHours()).padStart(2, '0');
    let minutes = String(time.getMinutes()).padStart(2, '0');
    let seconds = String(time.getSeconds()).padStart(2, '0');
    return `${hours}:${minutes}:${seconds}`;
}
function updateTime() {
    let now = new Date();
    let formattedTime = formatTime(now);
    let timeElement = document.getElementById('currentTime');
    currentTime.innerHTML = formattedTime;
}
setInterval(updateTime, 1000);

updateTime();