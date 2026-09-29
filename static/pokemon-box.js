// Maneja el click/Enter sobre un slot de la caja de pokemon y llena el
// panel de detalle de abajo con sus datos.
//
// Los datos vienen de los atributos data-* de cada .box-slot, que hoy los
// llena el servidor con datos de ejemplo, y mas adelante los llenara con lo
// que devuelva la API de sprites/base de datos real. El sprite (data-sprite)
// puede venir vacio: mientras tanto se muestra el mismo placeholder que ya
// se ve en la caja.
function pokelobbySelectPokemon(slot) {
    var name = slot.dataset.name || "";
    var pid = slot.dataset.pid || "";
    var price = slot.dataset.price || "";
    var isShiny = slot.dataset.shiny === "true";
    var spriteUrl = slot.dataset.sprite || "";

    document.getElementById("detail-name").textContent = "Name: " + name;
    document.getElementById("detail-pid").textContent = "PID: " + pid;
    document.getElementById("detail-price").textContent = "Base price: " + price;
    document.getElementById("detail-shiny").textContent = "Shiny: " + (isShiny ? "Yes" : "No");

    var spriteBox = document.getElementById("detail-sprite");
    spriteBox.innerHTML = "";
    if (spriteUrl) {
        var img = document.createElement("img");
        img.src = spriteUrl;
        img.alt = name;
        spriteBox.appendChild(img);
    } else {
        var placeholder = document.createElement("span");
        placeholder.className = "sprite-placeholder";
        spriteBox.appendChild(placeholder);
    }

    document.getElementById("detail-empty").classList.add("hidden");
    document.getElementById("detail-filled").classList.remove("hidden");

    var previous = document.querySelector(".box-slot.selected");
    if (previous) {
        previous.classList.remove("selected");
    }
    slot.classList.add("selected");
}