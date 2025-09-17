const input = document.getElementById('search-input');
const btn = document.getElementById('search-button');
const engine = document.getElementById('search-engine');
const lastSearchBtn = document.getElementById('back-button');
const hotKeysBtn = document.getElementById('hot-keywords-button');
const recordBtn = document.querySelectorAll('.history-item')
let lastSearch = '';

function getSearchEngineURL(query) {
    const searchEngine = engine.value;
    switch (searchEngine) {
        case "google":
            return `https://www.google.com/search?q=${encodeURIComponent(query)}`;
        case "bing":
            return `https://www.bing.com/search?q=${encodeURIComponent(query)}`;
            default:
                return `https://www.baidu.com/s?wd=${encodeURIComponent(query)}`;
}
}


function search() {
    const query = input.value.trim();
    if (query) {
        lastSearch = query;
        window.open(getSearchEngineURL(query), '_blank')
    }
}

btn.addEventListener('click',search);

input.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
        search();
    }
    });

lastSearchBtn.addEventListener('click', () => {
    if (!lastSearch){
            alert("No history!")
            return;
    }
    input.value = lastSearch;
    input.focus();
})

hotKeysBtn.addEventListener('click', () => {
    const words = ['南大家园','云家园','家园工作室','家园机房','南昌大学','家园小镇']
    const keyword = words[Math.floor(Math.random()*words.length)]
    input.value = keyword;
})

document.querySelectorAll('.history-item').forEach((item) => {
    item.addEventListener('click', (e) => {
        const text = e.target.textContent.trim();
        if (text) {
        window.open(getSearchEngineURL(text), '_blank')
        }

    })

})

