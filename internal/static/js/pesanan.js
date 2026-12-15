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
  console.log("menuju", arr.join("/"));
  window.location.href = arr.join("/");
}

document.getElementById("close_cart").addEventListener("click", close);

const pesanan_status = document.getElementById("pesanan_status");

async function update_status(e) {
  const button = e.target;
  const originalHTML = button.innerHTML;
  let status = "";
  try {
    const pesananID = document.querySelector('meta[name="pesanan-id"]').content;
    button.disabled = true;
    button.innerHTML = `
    <span class="inline-flex items-center justify-center gap-2">
      <span class="size-1.5 rounded-full bg-current animate-bounce [animation-delay:0ms]"></span>
      <span class="size-1.5 rounded-full bg-current animate-bounce [animation-delay:150ms]"></span>
      <span class="size-1.5 rounded-full bg-current animate-bounce [animation-delay:300ms]"></span>
    </span>
  `;
    const [response] = await Promise.all([
      fetch(`/meja/${noMeja}/pesanan/${pesananID}`, {
        method: "GET",
        headers: {
          "X-Requested-With": "XMLHttpRequest",
        },
      }),
      new Promise((resolve) => setTimeout(resolve, 1000)),
    ]);

    if (!response.ok) {
      throw new Error(`HTTP error: ${response.status}`);
    }

    const data = await response.json();
    pesanan_status.innerHTML = data.html;
    status = data.status;
  } catch (error) {
    Toast.show({
      type: "error",
      title: "Gagal!",
      message: "Terjadi kesalahan saat mengambil data.",
    });
    console.error(error);
  } finally {
    button.disabled = false;
    if (status == "confirmed") {
      button.innerHTML = `
        <i class="fa-solid fa-download me-1"></i>
        Simpan Invoice
      `;
      return;
    }
    button.innerHTML = originalHTML;
  }
}
