const sidebar = document.getElementById("sidebar");
const sidebarPanel = document.getElementById("sidebar-panel");
const sidebarOverlay = document.getElementById("sidebar-overlay");

const openSidebarButton = document.getElementById("open-sidebar");
const closeSidebarButton = document.getElementById("close-sidebar");

function openSidebar() {
  sidebar.classList.remove("invisible");

  // Beri kesempatan browser menerapkan visibility
  requestAnimationFrame(() => {
    sidebarPanel.classList.remove("-translate-x-full");
    sidebarOverlay.classList.remove("opacity-0");
  });

  document.body.classList.add("overflow-hidden");
}

function closeSidebar() {
  sidebarPanel.classList.add("-translate-x-full");
  sidebarOverlay.classList.add("opacity-0");

  // Tunggu animasi selesai sebelum menyembunyikan sidebar
  setTimeout(() => {
    sidebar.classList.add("invisible");
  }, 300);

  document.body.classList.remove("overflow-hidden");
}

openSidebarButton.addEventListener("click", openSidebar);
closeSidebarButton.addEventListener("click", closeSidebar);
sidebarOverlay.addEventListener("click", closeSidebar);

const modal = document.getElementById("modal");
const modalContent = document.getElementById("modal-content");

const stok_produk_input = document.getElementById("stok_produk_input");
const nama_produk = document.getElementById("nama_produk");
let selectedProduk;
const openModal = (produk) => {
  selectedProduk = produk;
  nama_produk.textContent = produk.nama;
  stok_produk_input.value = produk.stok;

  modal.classList.remove("hidden");
  modal.classList.add("flex");
  document.body.classList.add("overflow-hidden");

  // Memulai dari kondisi awal
  requestAnimationFrame(() => {
    modal.classList.remove("opacity-0");
    modalContent.classList.remove("opacity-0", "scale-95");

    modalContent.classList.add("opacity-100", "scale-100");
  });
};

const closeModal = () => {
  modal.classList.add("opacity-0");
  modalContent.classList.remove("opacity-100", "scale-100");
  document.body.classList.remove("overflow-hidden");

  modalContent.classList.add("opacity-0", "scale-95");

  // Tunggu animasi selesai
  setTimeout(() => {
    modal.classList.add("hidden");
    modal.classList.remove("flex");
  }, 200);
};

const produkList = document.getElementById("produk-list");

produkList.addEventListener("click", (e) => {
  const el = e.target.closest(".produk-card");

  if (!el || !produkList.contains(el)) return;

  try {
    const encoded = el.dataset.produk;

    const bytes = Uint8Array.from(atob(encoded), (char) => char.charCodeAt(0));

    const produk = JSON.parse(new TextDecoder().decode(bytes));

    openModal(produk);
  } catch (error) {
    console.error("Gagal membaca data pesanan:", error);
  }
});

document.getElementById("close-modal").addEventListener("click", closeModal);

document.getElementById("cancel-modal").addEventListener("click", closeModal);

// Klik area luar modal
let mouseDownOnOverlay = false;

modal.addEventListener("mousedown", (e) => {
  mouseDownOnOverlay = e.target === modal;
});

modal.addEventListener("mouseup", (e) => {
  if (mouseDownOnOverlay && e.target === modal) {
    closeModal();
  }

  mouseDownOnOverlay = false;
});

// Tombol Escape
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !modal.classList.contains("hidden")) {
    closeModal();
  }
});

const konfirmasi_button = document.getElementById("konfirmasi_button");

stok_produk_input.addEventListener("input", (event) => {
  konfirmasi_button.disabled = event.target.value == selectedProduk.stok;
});

const csrfToken = document.querySelector('meta[name="csrf-token"]').content;

modalContent.addEventListener("submit", async (e) => {
  e.preventDefault();
  konfirmasi_button.disabled = true;
  try {
    const input = {
      stok: Number(stok_produk_input.value),
    };
    console.log(input);
    const response = await fetch(`/staff/stok/${selectedProduk.id}`, {
      method: "PATCH",
      headers: {
        "X-CSRF-Token": csrfToken,
        "X-Requested-With": "XMLHttpRequest",
      },
      body: JSON.stringify(input),
    });
    if (!response.ok) {
      throw new Error(`HTTP error: ${response.status}`);
    }

    const data = await response.json();
    produkList.innerHTML = data.html;
    Toast.show({
      type: "success",
      title: "Berhasil update!",
      message: `Stok ${data.produk_nama} sekarang adalah ${input.stok}`,
    });
    // Tutup modal
    closeModal();
  } catch (error) {
    console.error(error);
    Toast.show({
      type: "error",
      title: "Gagal!",
      message: "Terjadi kesalahan saat update data.",
    });
  } finally {
    konfirmasi_button.disabled = false;
  }
});

async function refetchList() {
  const filter = document.querySelector("select#filter");
  const sort = document.querySelector("select#sort");
  filter.disabled = true;
  sort.disabled = true;
  try {
    const params = new URLSearchParams({
      sort: sort.value,
      filter: Number(filter.value),
    });
    const response = await fetch(`/staff/stok?${params.toString()}`, {
      method: "GET",
      headers: {
        "X-Requested-With": "XMLHttpRequest",
      },
    });
    if (!response.ok) {
      throw new Error(`HTTP error: ${response.status}`);
    }
    const data = await response.json();
    // console.log(data);
    produkList.innerHTML = data.html;
  } catch (error) {
    console.error(error);
    Toast.show({
      type: "error",
      title: "Gagal!",
      message: "Terjadi kesalahan saat ambil data.",
    });
  } finally {
    filter.disabled = false;
    sort.disabled = false;
  }
}
