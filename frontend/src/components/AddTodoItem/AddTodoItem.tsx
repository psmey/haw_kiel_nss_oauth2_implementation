import * as React from 'react';
import { useState } from "react";
import { TasksApi, Configuration, type IncomingTask, type OutgoingTask } from "../../api"; // adjust path
import Input from '@mui/joy/Input';
import Button from '@mui/joy/Button';
import AddIcon from '@mui/icons-material/Add';
import Box from '@mui/joy/Box';

interface AddTodoItemProps {
  onTaskAdded: (newTask: OutgoingTask) => void;
}

const api = new TasksApi(
  new Configuration({ basePath: "http://localhost:8081/api/v1" })
);

export function AddTodoItem({ onTaskAdded }: AddTodoItemProps) {
  const [title, setTitle] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleAddTodo = async (event: React.FormEvent) => {
    event.preventDefault();
    if (title.trim() === '') {
      setError('Task title cannot be empty.');
      return;
    }

    setIsSubmitting(true);
    setError(null);

    const newTaskData: IncomingTask = {
      title: title.trim(),
      done: false,
    };

    try {
      const response = await api.postTask(newTaskData);
      onTaskAdded(response.data);
      setTitle('');
    } catch (err) {
      console.error("Failed to add todo:", err);
      setError("Failed to add task. Please try again.");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: 'column',
        gap: 1,
        my: 2
      }}
    >
      <Box
        component="form"
        onSubmit={handleAddTodo}
        sx={{ display: 'flex', gap: 1 }}
      >
        <Input
          placeholder="What needs to be done?"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          fullWidth
          disabled={isSubmitting}
          error={!!error}
        />
        <Button
          type="submit"
          variant="solid"
          color="primary"
          loading={isSubmitting}
          endDecorator={<AddIcon />}
        >
          Add
        </Button>
      </Box>
      {error && (
        <p
          style={{
            color: 'red',
            fontSize: '0.875rem',
            marginTop: 0
          }}
        >
          {error}
        </p>
      )}
    </Box>
  );
}
