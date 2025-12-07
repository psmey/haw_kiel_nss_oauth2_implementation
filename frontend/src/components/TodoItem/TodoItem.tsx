import Checkbox from "@mui/joy/Checkbox";

interface TodoItemProps {
  label: string;
  checked?: boolean;
}

export function TodoItem({ label, checked = false }: TodoItemProps) {
  return (<Checkbox label={label} checked={checked} />)
}
