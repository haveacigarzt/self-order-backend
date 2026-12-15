const Toast = (() => {
  const container = document.getElementById("toast-container");

  const configs = {
    success: {
      icon: "fa-circle-check",
      color: "text-green-600",
      bg: "bg-green-100",
    },
    error: {
      icon: "fa-circle-xmark",
      color: "text-red-600",
      bg: "bg-red-100",
    },
    warning: {
      icon: "fa-triangle-exclamation",
      color: "text-amber-600",
      bg: "bg-amber-100",
    },
    info: {
      icon: "fa-circle-info",
      color: "text-blue-600",
      bg: "bg-blue-100",
    },
  };

  function show({
    type = "info",
    title = "",
    message = "",
    duration = 5000,
  } = {}) {
    if (!container) return;

    const config = configs[type] || configs.info;

    const toast = document.createElement("div");

    toast.className = `
      pointer-events-auto
      flex items-start gap-3 p-4
      bg-white border border-gray-200
      rounded-lg shadow-lg
      opacity-0 translate-x-5
      transition-all duration-500 ease-in-out
    `;

    // Menggunakan textContent agar pesan tidak dieksekusi sebagai HTML.
    const icon = document.createElement("div");
    icon.className = `
      flex shrink-0 items-center justify-center
      w-9 h-9 rounded-full ${config.bg} ${config.color}
    `;

    const iconElement = document.createElement("i");
    iconElement.className = `fa-solid ${config.icon}`;
    icon.appendChild(iconElement);

    const content = document.createElement("div");
    content.className = "flex-1 min-w-0";

    if (title) {
      const heading = document.createElement("p");
      heading.className = "font-semibold text-sm text-gray-800";
      heading.textContent = title;
      content.appendChild(heading);
    }

    const description = document.createElement("p");
    description.className = "text-sm text-gray-500 break-words";
    description.textContent = message;
    content.appendChild(description);

    const close = document.createElement("button");
    close.type = "button";
    close.className = "text-gray-400 hover:text-gray-700";
    close.innerHTML = "&times;";
    close.setAttribute("aria-label", "Tutup notifikasi");

    toast.append(icon, content, close);
    container.appendChild(toast);

    let timeout;

    function remove() {
      clearTimeout(timeout);

      toast.classList.remove("opacity-100", "translate-x-0");
      toast.classList.add("opacity-0", "translate-x-5");

      setTimeout(() => toast.remove(), 300);
    }

    close.addEventListener("click", remove);

    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        toast.classList.remove("opacity-0", "translate-x-5");
        toast.classList.add("opacity-100", "translate-x-0");
      });
    });

    if (duration > 0) {
      timeout = setTimeout(remove, duration);
    }

    return { close: remove };
  }

  return { show };
})();
