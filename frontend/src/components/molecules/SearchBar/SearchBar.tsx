import { Component, createSignal, onCleanup } from 'solid-js';
import { Input } from '~/components/atoms/Input';
import { SearchIcon } from '~/components/atoms/Icon';
import { debounce } from '~/utils';

export interface SearchBarProps {
  placeholder?: string;
  initialValue?: string;
  debounceMs?: number;
  onSearch: (query: string) => void;
  class?: string;
}

export const SearchBar: Component<SearchBarProps> = (props) => {
  const [value, setValue] = createSignal(props.initialValue ?? '');

  const debouncedSearch = debounce((q: string) => props.onSearch(q), props.debounceMs ?? 400);

  onCleanup(() => {
    // nothing to clean; debounce timer will fire at most once
  });

  function handleInput(e: InputEvent) {
    const q = (e.currentTarget as HTMLInputElement).value;
    setValue(q);
    debouncedSearch(q);
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      props.onSearch(value());
    }
    if (e.key === 'Escape') {
      setValue('');
      props.onSearch('');
    }
  }

  return (
    <Input
      type="search"
      value={value()}
      placeholder={props.placeholder ?? 'Search…'}
      onInput={handleInput}
      onKeyDown={handleKeyDown}
      leading={<SearchIcon />}
      class={props.class}
    />
  );
};
