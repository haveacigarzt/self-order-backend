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

const pesanan_id_title = document.getElementById("pesanan_id_title");
const pesanan_produk_list_container = document.getElementById(
  "pesanan_produk_list_container",
);

let selectedPesanan = {};

const openModal = (pesanan) => {
  selectedPesanan = pesanan;
  pesanan_id_title.textContent = pesanan.id;
  let pesanan_produk_list = "";
  pesanan.pesanan_produk.forEach((el) => {
    let img_component = "";
    const thumbnail_url = el.produk.gambar[0].filepath;
    if (thumbnail_url) {
      img_component += `
            <img
              src="/static/uploads/${thumbnail_url}"
              alt=""
              class="aspect-square object-cover rounded-lg"
            >
          `;
    } else {
      img_component += `
            <img
              src="/static/img/placeholder.svg"
              alt="Placeholder"
              class="aspect-square object-cover rounded-lg"
            >
          `;
    }
    pesanan_produk_list += `
          <label for="${el.produk.id}" class="block p-3 border-b border-gray-300 last:border-b-0">
            <div class="flex justify-between gap-3">
              <div class="flex-1">
                ${img_component}
              </div>
              <div class="flex-6">
                <div class="truncate">
                  ${el.produk.qty} &times; ${el.produk.nama}
                </div>
                <div class="text-sm italic font-light">
                  <i class="fa-regular fa-note-sticky"></i>
                  ${el.produk.catatan}
                </div>
              </div>
              <div>
                <input id="${el.produk.id}" type="checkbox" name="${el.produk.id}" required>
              </div>
            </div>
          </label>`;
  });

  pesanan_produk_list_container.innerHTML = pesanan_produk_list;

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

const pesanan_list = document.getElementById("pesanan_list");
const produkList = document.getElementById("produk-list");

produkList.addEventListener("click", (e) => {
  const el = e.target.closest(".card-pesanan");

  if (!el || !produkList.contains(el)) return;
  console.log("clicked");

  try {
    const encoded = el.dataset.pesanan;

    const bytes = Uint8Array.from(atob(encoded), (char) => char.charCodeAt(0));

    const pesanan = JSON.parse(new TextDecoder().decode(bytes));

    openModal(pesanan);
  } catch (error) {
    console.error("Gagal membaca data pesanan:", error);
  }
});

document.getElementById("close-modal").addEventListener("click", closeModal);

document.getElementById("cancel-modal").addEventListener("click", closeModal);

// Klik area luar modal
modal.addEventListener("click", (e) => {
  if (e.target === modal) {
    closeModal();
  }
});

// Tombol Escape
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !modal.classList.contains("hidden")) {
    closeModal();
  }
});

const konfirmasi_button = document.getElementById("konfirmasi_button");

const csrfToken = document.querySelector('meta[name="csrf-token"]').content;

modalContent.addEventListener("submit", async (e) => {
  e.preventDefault();
  konfirmasi_button.disabled = true;
  try {
    // console.log(
    //   `/staff/pesanan/${selectedPesanan.status}/${selectedPesanan.id}`,
    // );
    const response = await fetch(
      `/staff/pesanan/${selectedPesanan.status}/${selectedPesanan.id}`,
      {
        method: "PATCH",
        headers: {
          "X-CSRF-Token": csrfToken,
        },
      },
    );
    if (!response.ok) {
      throw new Error("Gagal memperbarui status pesanan");
    }
    console.log("Status pesanan berhasil diperbarui");
    // Tutup modal
    closeModal();
    if (response.redirected) {
      window.location.href = response.url;
    }
  } catch (error) {
    console.error(error);
    alert(error.message || "Terjadi kesalahan");
  } finally {
    konfirmasi_button.disabled = false;
  }
});

// Audio
const bell = new Audio("/static/sounds/bell.wav");
const select = new Audio("/static/sounds/select.wav");
bell.volume = 0.9;
select.volume = 0.9;

let audioEnabled = false;

const audioModal = document.getElementById("audio-modal");
const activateButton = document.getElementById("aktifkan-notifikasi");

const countPaid = document.getElementById("count_paid");

activateButton.addEventListener("click", async () => {
  try {
    // Aktivasi audio melalui interaksi pengguna
    bell.muted = true;
    await select.play();

    bell.pause();
    bell.currentTime = 0;
    bell.muted = false;

    audioEnabled = true;

    // Tutup modal setelah audio berhasil diaktifkan
    audioModal.classList.add("hidden");
  } catch (error) {
    console.error("Gagal mengaktifkan audio:", error);
  }
});

// WS
const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";

const socket = new WebSocket(`${protocol}//${window.location.host}/ws/staff`);

socket.addEventListener("open", () => {
  console.log("WebSocket connected");
});

// WebSocket notification
socket.addEventListener("message", async (event) => {
  const data = JSON.parse(event.data);

  if (data.type === "new_order") {
    if (audioEnabled) {
      try {
        bell.currentTime = 0;
        await bell.play();
      } catch (error) {
        console.error("Gagal memainkan suara:", error);
      }
    }
    pesanan_list.insertAdjacentHTML("beforeend", data.html);
    countPaid.textContent = data.count_pesanan.Paid;
    Toast.show({
      type: "info",
      title: "Informasi",
      message: `Ada pesanan baru (ID: ${data.pesanan_id})`,
    });
  }
});

socket.addEventListener("close", () => {
  console.log("WebSocket disconnected");
  // bikin modal paksa user reload manual
});

document.addEventListener("click", async (e) => {
  const el = e.target.closest(".staff-nav-el");

  if (!el) return;

  try {
    const url = el.dataset.url;

    const response = await fetch(url, {
      method: "GET",
      headers: {
        "X-Requested-With": "XMLHttpRequest",
      },
    });

    if (!response.ok) {
      throw new Error(`HTTP error: ${response.status}`);
    }

    const data = await response.json();

    produkList.innerHTML = data.html;
  } catch (error) {
    console.error("Gagal mengambil pesanan:", error);
    Toast.show({
      type: "error",
      title: "Gagal!",
      message: "Terjadi kesalahan saat mengambil data.",
    });
  }
});

document.addEventListener("keydown", (event) => {
  if (event.key === "Control") {
    // Close your modal here
    // Toast.show({
    //   type: "success",
    //   title: "Berhasil!",
    //   message: "Produk berhasil ditambahkan.",
    // });
    Toast.show({
      type: "error",
      title: "Gagal!",
      message: "Terjadi kesalahan saat menyimpan data.",
    });
    // Toast.show({
    //   type: "warning",
    //   message: "Stok produk hampir habis.",
    // });
    // Toast.show({
    //   type: "info",
    //   title: "Informasi",
    //   message: "Ada pesanan baru.",
    // });
    // Toast.show({
    //   type: "success",
    //   message: "Status pesanan diperbarui.",
    //   duration: 5000,
    // });
  }
});
