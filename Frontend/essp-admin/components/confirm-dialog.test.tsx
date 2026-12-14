import { describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ConfirmDialog } from '@/components/confirm-dialog';
import { TableError } from '@/components/table-error';
import { TableLoading } from '@/components/table-loading';

describe('ConfirmDialog', () => {
  it('names the record in the description and offers cancel', () => {
    render(
      <ConfirmDialog
        open
        onOpenChange={() => {}}
        title="Delete tenant"
        description={'This deletes "Acme 625350" and everything under it.'}
        onConfirm={() => {}}
      />
    );

    expect(screen.getByText('Delete tenant')).toBeInTheDocument();
    expect(screen.getByText(/Acme 625350/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /cancel/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /delete/i })).toBeInTheDocument();
  });

  it('runs onConfirm, then closes on success', async () => {
    const user = userEvent.setup();
    const onConfirm = vi.fn().mockResolvedValue(undefined);
    const onOpenChange = vi.fn();

    render(
      <ConfirmDialog
        open
        onOpenChange={onOpenChange}
        title="Delete tenant"
        description="Consequence"
        onConfirm={onConfirm}
      />
    );

    await user.click(screen.getByRole('button', { name: /delete/i }));

    await waitFor(() => expect(onConfirm).toHaveBeenCalledTimes(1));
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it('calls onOpenChange(false) from Cancel without confirming', async () => {
    const user = userEvent.setup();
    const onConfirm = vi.fn();
    const onOpenChange = vi.fn();

    render(
      <ConfirmDialog
        open
        onOpenChange={onOpenChange}
        title="Delete tenant"
        description="Consequence"
        onConfirm={onConfirm}
      />
    );

    await user.click(screen.getByRole('button', { name: /cancel/i }));

    expect(onConfirm).not.toHaveBeenCalled();
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it('uses a custom confirm label', () => {
    render(
      <ConfirmDialog
        open
        onOpenChange={() => {}}
        title="Revoke API key"
        description="Requests start failing immediately."
        confirmLabel="Revoke"
        onConfirm={() => {}}
      />
    );

    expect(screen.getByRole('button', { name: /revoke/i })).toBeInTheDocument();
  });
});

describe('TableError', () => {
  it('names what failed and offers retry only when a handler is given', async () => {
    const user = userEvent.setup();
    const onRetry = vi.fn();

    render(<TableError what="tenants" onRetry={onRetry} />);

    expect(screen.getByRole('alert')).toHaveTextContent('Could not load tenants');
    await user.click(screen.getByRole('button', { name: /try again/i }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('omits the retry button when no handler is passed', () => {
    render(<TableError what="audit logs" />);
    expect(screen.queryByRole('button', { name: /try again/i })).not.toBeInTheDocument();
  });
});

describe('TableLoading', () => {
  it('announces a text label to assistive tech', () => {
    render(<TableLoading label="Loading tenants" />);
    expect(screen.getByRole('status')).toHaveTextContent('Loading tenants');
  });
});