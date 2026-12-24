import type { ReactNode } from "react";
import * as Dialog from "@radix-ui/react-dialog";

interface ModalProps {
  open: boolean;
  onClose: () => void;
  children: ReactNode;
  title?: string;
  overlayClassName?: string;
  align?: "center" | "top";
  testId?: string;
}

export function Modal({ open, onClose, children, title = "Dialog", overlayClassName = "bg-black/60", align = "center", testId }: ModalProps) {
  return (
    <Dialog.Root open={open} onOpenChange={(next) => { if (!next) onClose(); }}>
      <Dialog.Portal>
        <Dialog.Overlay className={`fixed inset-0 z-50 ${overlayClassName}`} />
        <Dialog.Content
          data-testid={testId}
          aria-describedby={undefined}
          aria-label={title}
          onClick={(e) => { if (e.target === e.currentTarget) onClose(); }}
          className={`fixed inset-0 z-50 flex justify-center p-4 pointer-events-none ${align === "top" ? "items-start pt-[15vh]" : "items-center"}`}
        >
          <Dialog.Title className="sr-only">{title}</Dialog.Title>
          <div
            className="pointer-events-auto w-full flex justify-center"
            onClick={(e) => { if (e.target === e.currentTarget) onClose(); }}
          >
            {children}
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
