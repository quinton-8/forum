# Developer 2: Content & Features Implementation Guide

This guide outlines the step-by-step process for building the forum backend features built by alphonce oyunga .

## 1. Interface Contract (Shared Layer)
Ensure the shared context key is correctly defined in `internal/models/models.go`.

- **Action:** Add the following to `internal/models/models.go`:
  ```go
  type ContextKey string
  const UserContextKey ContextKey = "user"
  ```

## 2. Authentication & Middleware
All protected routes must redirect unauthenticated users to `/login`.

- **Action:** Implement an `AuthMiddleware` that checks the request context for `UserContextKey`.
- **Logic:**
  - If the user is missing from context, redirect to `/login`.
  - Otherwise, call the next handler.

## 3. Post Listing (GET /)
Visible to all users — no authentication required.

- **Action:** Implement the root handler to fetch all posts.
- **Requirements:**
  - Return posts with: `username`, `categories`, and `reaction counts` (likes/dislikes).
  - Use a database join or multiple queries to aggregate this data efficiently.

## 4. Post Detail (GET /posts/{id})
Visible to all users — no authentication required.

- **Action:** Implement a handler to fetch a single post by its ID.
- **Logic:**
  - If the post doesn't exist, return `404 Not Found`.
  - Include all comments associated with the post.
  - Each comment must include its own reaction counts.

## 5. Post Creation (GET + POST /posts/create)
Protected — requires authentication.

- **Action:** Implement handlers for showing the creation form and processing the submission.
- **Logic (POST):**
  - Validate that `title` and `content` are non-empty; return `400 Bad Request` if they are.
  - Ensure at least one category is selected.
  - On success, redirect to `/`.

## 6. Comments (POST /comments/create)
Protected — requires authentication.

- **Action:** Implement a handler to create comments on existing posts.
- **Logic:**
  - Validate that `post_id` references an existing post; return `404 Not Found` if it doesn't.
  - Validate `content` is non-empty; return `400 Bad Request` if missing.

## 7. Reactions (POST /reactions/post and /reactions/comment)
Protected — requires authentication.

- **Action:** Implement a unified or separate reaction handler for posts and comments.
- **Logic:**
  - Accept `type`: "like" or "dislike"; return `400 Bad Request` for any other value.
  - **Toggle Logic:**
    - If no existing reaction: **Insert** new reaction.
    - If same reaction exists: **Delete** (un-react).
    - If opposite reaction exists: **Update** to the new type.
- **Visibility:** Ensure reaction counts are calculated correctly and visible to all users.

## 8. Filters (GET /filter)
Implement filtering based on query parameters.

- **Routes:**
  - `?by=category&id={id}`: Public — posts in a specific category.
  - `?by=myposts`: Protected — posts created by the logged-in user.
  - `?by=liked`: Protected — posts liked by the logged-in user.

## 9. Unit Testing
Verify each feature with automated tests.

- **Test Cases:**
  1. **Post Create (Auth):** Unauthenticated request redirects to `/login`.
  2. **Post Create (Validation):** Missing title returns `400`.
  3. **Post Detail (Existence):** Invalid ID returns `404`.
  4. **Reaction Toggle:** Liking the same post twice removes the like.
  5. **Filter by Category:** Returns only posts in that category.
  6. **Filter My Posts (Auth):** Unauthenticated request redirects to `/login`.
