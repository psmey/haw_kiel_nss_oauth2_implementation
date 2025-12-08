import Checkbox from "@mui/joy/Checkbox";
import type { ChangeEvent } from "react";

interface TodoItemProps {
  label: string;
  checked?: boolean;
  onChange: (newValue: boolean) => void;
}

export function TodoItem({ label, checked = false, onChange }: TodoItemProps) {
  return (
    <Checkbox
      label={label}
      checked={checked}
      onChange={(event: ChangeEvent<HTMLInputElement>) => onChange(event.target.checked)}
    />
  )
}
