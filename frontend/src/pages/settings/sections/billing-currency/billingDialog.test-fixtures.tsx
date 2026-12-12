import { useState, type ReactNode } from "react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, vi } from "vitest";
import { LocaleProvider } from "@/i18n/LocaleProvider";

type DialogControl = { open: boolean; onOpenChange: (open: boolean) => void };

// Model the Settings owner: closing really unmounts the overlay. Wait for
// focus to return while its opener and the owning document are still alive.
export function openBillingDialog(content: (control: DialogControl) => ReactNode) {
  const close = vi.fn();
  function Host() {
    const [open, setOpen] = useState(false);
    return (
      <LocaleProvider>
        <button onClick={() => setOpen(true)}>Open</button>
        {content({ open, onOpenChange: (next) => { setOpen(next); close(next); } })}
      </LocaleProvider>
    );
  }
  render(<Host />);
  const opener = screen.getByRole("button", { name: "Open" });
  opener.focus();
  fireEvent.click(opener);
  return {
    close,
    async waitForClose() {
      await waitFor(() => expect(opener).toHaveFocus());
      expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();
    },
  };
}
