(() => {
  const seatForm = document.querySelector("[data-seat-form]");
  if (!seatForm) return;

  const seats = [...seatForm.querySelectorAll("[data-seat]")];
  const selectedInput = seatForm.querySelector("[data-selected-seats]");
  const names = seatForm.querySelector("[data-seat-names]");
  const count = seatForm.querySelector("[data-seat-count]");
  const ticketTotal = seatForm.querySelector("[data-ticket-total]");
  const grandTotal = seatForm.querySelector("[data-grand-total]");
  const message = seatForm.querySelector("[data-seat-message]");
  const checkout = seatForm.querySelector("[data-checkout-button]");
  const selected = new Set();

  const render = () => {
    const values = [...selected];
    selectedInput.value = values.join(",");
    names.textContent = values.length ? values.join(", ") : "None selected";
    count.textContent = values.length;
    ticketTotal.textContent = `₹${values.length * 250}`;
    grandTotal.textContent = values.length ? `₹${values.length * 250 + 40}` : "₹0";
    checkout.disabled = values.length === 0;
    message.textContent = values.length
      ? `${values.length} of 4 seats selected.`
      : "Select 1 to 4 seats to continue.";
  };

  seats.forEach((seat) => {
    seat.addEventListener("click", () => {
      const value = seat.dataset.seat;
      if (selected.has(value)) {
        selected.delete(value);
        seat.classList.remove("selected");
        seat.setAttribute("aria-pressed", "false");
      } else if (selected.size < 4) {
        selected.add(value);
        seat.classList.add("selected");
        seat.setAttribute("aria-pressed", "true");
      } else {
        message.textContent = "You can select a maximum of 4 seats.";
        message.classList.add("error-text");
        setTimeout(() => message.classList.remove("error-text"), 1200);
      }
      render();
    });
  });

  seatForm.addEventListener("submit", (event) => {
    if (selected.size < 1 || selected.size > 4) event.preventDefault();
  });
})();
