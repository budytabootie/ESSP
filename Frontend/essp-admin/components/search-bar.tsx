import { useCallback, useRef } from 'react';
import { Input } from '@/components/ui/input';
import { Search } from 'lucide-react';

interface SearchBarProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  debounceMs?: number;
}

export function SearchBar({ value, onChange, placeholder = 'Search...', debounceMs = 300 }: SearchBarProps) {
  const timeoutId = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  const debouncedOnChange = useCallback(
    (val: string) => {
      clearTimeout(timeoutId.current);
      timeoutId.current = setTimeout(() => onChange(val), debounceMs);
    },
    [onChange, debounceMs]
  );

  return (
    <div className="relative">
      <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground w-4 h-4" aria-hidden="true" />
      <Input
        type="text"
        value={value}
        onChange={(e) => debouncedOnChange(e.target.value)}
        placeholder={placeholder}
        className="pl-10"
        autoComplete="off"
        name="search"
      />
    </div>
  );
}
