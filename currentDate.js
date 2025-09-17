function formatDate(date) {
    let year = date.getFullYear();
    let month = String(date.getMonth() + 1).padStart(2, '0');
    let day = String(date.getDate()).padStart(2, '0');
    return `${year}-${month}-${day}`;
}
function updateTime() {
    let now = new Date();
    let formattedTime = formatTime(now);
    let formattedDate = formatDate(now);
    let timeElement = document.getElementById('currentDate');
    currentDate.innerHTML = formattedDate;
}
setInterval(updateTime, 1000);

updateTime();