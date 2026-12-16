// Maneja el click/Enter sobre un slot de la caja de pokemon y llena el
// panel de detalle de abajo con sus datos.
//
// Los datos vienen de los atributos data-* de cada .box-slot, que el servidor
// llena desde la base de datos. El sprite (data-sprite) puede venir vacio:
// en ese caso se muestra el mismo placeholder que ya se ve en la caja.
function pokelobbySelectPokemon(slot) {
    var name = slot.dataset.name || "";
    var pid = slot.dataset.pid || "";
    var stats = slot.dataset.stats || "";
    var isShiny = slot.dataset.shiny === "true";
    var spriteUrl = slot.dataset.sprite || "";

    document.getElementById("detail-name").textContent = "Name: " + name;
    document.getElementById("detail-pid").textContent = "PID: " + pid;
    document.getElementById("detail-stats").textContent = "Total stats: " + stats;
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

    // si esta publicado, se dice como (venta o trade)
    var listingId = slot.dataset.listingId || "0";
    var listing = document.getElementById("detail-listing");
    if (listingId !== "0") {
        listing.textContent = slot.dataset.listingType === "venta"
            ? "For sale: " + slot.dataset.listingPrice + " pc"
            : "Up for trade for: " + slot.dataset.listingWanted;
        listing.classList.remove("hidden");
    } else {
        listing.classList.add("hidden");
    }

    // acciones (solo existen en la caja propia): vender/tradear o cancelar
    var actions = document.getElementById("detail-actions");
    if (actions) {
        actions.querySelectorAll(".action-pid").forEach(function (input) {
            input.value = pid;
        });
        document.getElementById("cancel-listing-id").value = listingId;
        document.getElementById("action-listed").classList.toggle("hidden", listingId === "0");
        document.getElementById("action-new").classList.toggle("hidden", listingId !== "0");
        actions.classList.remove("hidden");

        // datos para la confirmacion de liberar
        document.getElementById("release-name").textContent = name;
        document.getElementById("release-listed").classList.toggle("hidden", listingId === "0");
    }

    document.getElementById("detail-empty").classList.add("hidden");
    document.getElementById("detail-filled").classList.remove("hidden");

    var previous = document.querySelector(".box-slot.selected");
    if (previous) {
        previous.classList.remove("selected");
    }
    slot.classList.add("selected");
}

// Liberar: el boton abre la confirmacion; "Release" manda el formulario y
// "Cancel" (method="dialog") solo la cierra.
document.addEventListener("DOMContentLoaded", function () {
    var button = document.getElementById("btn-release");
    var dialog = document.getElementById("release-dialog");
    if (!button || !dialog) {
        return;
    }
    button.addEventListener("click", function () {
        dialog.showModal();
    });
    // click fuera del cuadro: cerrar
    dialog.addEventListener("click", function (event) {
        if (event.target === dialog) {
            dialog.close();
        }
    });
});
