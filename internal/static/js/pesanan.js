document.addEventListener("DOMContentLoaded", () => {
  const elements = document.querySelectorAll("[data-harga]");
  const formatter = new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  });
  elements.forEach((element) => {
    const harga = Number(element.dataset.harga);
    const formatted = formatter.format(harga);
    element.textContent = formatted;
  });
});

const noMeja = document.querySelector('meta[name="nomor-meja"]').content;

const arr = window.location.href.split("/");
arr.pop();

function close() {
  window.location.href = arr.join("/");
}

document.getElementById("close_cart").addEventListener("click", close);
