# Linked List Implementation in Go

A comprehensive implementation of a singly linked list data structure in Go with all basic operations.

## Features

### Core Operations
- **Insert**: At beginning, end, or specific position
- **Delete**: From beginning, end, specific position, or by value
- **Search**: Find element position by value
- **Access**: Get element at specific position
- **Utility**: Size, empty check, display, clear

### Advanced Operations
- **Reverse**: Reverse the entire list
- **ToSlice**: Convert linked list to Go slice
- **Display**: Pretty print the list

## Structure

```go
type Node struct {
    Data int
    Next *Node
}

type LinkedList struct {
    Head *Node
    Size int
}
```

## Usage

### Creating a New List
```go
ll := linked_list.NewLinkedList()
```

### Insertion Operations
```go
// Insert at beginning
ll.InsertAtBeginning(10)

// Insert at end
ll.InsertAtEnd(20)

// Insert at specific position (0-indexed)
err := ll.InsertAtPosition(15, 1)
```

### Deletion Operations
```go
// Delete from beginning
err := ll.DeleteFromBeginning()

// Delete from end
err := ll.DeleteFromEnd()

// Delete at specific position
err := ll.DeleteAtPosition(1)

// Delete by value (first occurrence)
err := ll.DeleteByValue(15)
```

### Search and Access
```go
// Search for value (returns position or -1)
position := ll.Search(20)

// Get value at position
value, err := ll.Get(1)
```

### Utility Operations
```go
// Check if empty
isEmpty := ll.IsEmpty()

// Get size
size := ll.GetSize()

// Display list
ll.Display()

// Convert to slice
slice := ll.ToSlice()

// Reverse list
ll.Reverse()

// Clear all elements
ll.Clear()
```

## Time Complexity

| Operation | Time Complexity |
|-----------|----------------|
| Insert at Beginning | O(1) |
| Insert at End | O(n) |
| Insert at Position | O(n) |
| Delete from Beginning | O(1) |
| Delete from End | O(n) |
| Delete at Position | O(n) |
| Delete by Value | O(n) |
| Search | O(n) |
| Access by Position | O(n) |

## Space Complexity
- **Overall**: O(n) where n is the number of elements
- **Per Operation**: O(1) additional space

## Running the Code

### Run Tests
```bash
cd DSA_GOLANG/linked_list
go test -v
```

### Run Example
```bash
cd DSA_GOLANG/linked_list
go run example.go
```

## Example Output
```
=== Linked List Implementation Demo ===

Created new linked list. Size: 0, Empty: true

--- Inserting at Beginning ---
List: 10 -> 20 -> 30
Size: 3

--- Inserting at End ---
List: 10 -> 20 -> 30 -> 40 -> 50
Size: 5

--- Inserting at Position ---
Inserted 25 at position 2
List: 10 -> 20 -> 25 -> 30 -> 40 -> 50
```

## Key Features

1. **Memory Efficient**: Only allocates memory as needed
2. **Type Safe**: Uses Go's type system for compile-time safety
3. **Error Handling**: Proper error handling for invalid operations
4. **Well Tested**: Comprehensive test suite included
5. **Clean API**: Intuitive method names and consistent interface

## Use Cases

- **Dynamic Arrays**: When you need dynamic sizing
- **Undo Operations**: Stack-like behavior with easy insertion/deletion
- **Music Playlists**: Sequential data with frequent additions/removals
- **Browser History**: Navigation with forward/backward operations
- **Implementation Base**: Foundation for other data structures (stacks, queues)

## Limitations

- **No Random Access**: O(n) time to access elements by index
- **Extra Memory**: Pointer overhead for each node
- **Cache Performance**: Not cache-friendly due to non-contiguous memory
- **Single Direction**: Only forward traversal (singly linked)

## Future Enhancements

- Doubly linked list implementation
- Generic type support (using Go generics)
- Iterator pattern implementation
- Concurrent-safe version with mutexes