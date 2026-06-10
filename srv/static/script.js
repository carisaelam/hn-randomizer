// HN Randomizer Frontend JavaScript

// UI Elements
const storyCard = document.getElementById('story-card');
const emptyState = document.getElementById('empty-state');
const loading = document.getElementById('loading');
const errorCard = document.getElementById('error');
const randomizeBtn = document.getElementById('randomize-btn');

// Story elements
const storyTitle = document.getElementById('story-title');
const storyPoints = document.getElementById('story-points');
const storyComments = document.getElementById('story-comments');
const storyAuthor = document.getElementById('story-author');
const storyTime = document.getElementById('story-time');
const storyLink = document.getElementById('story-link');
const hnLink = document.getElementById('hn-link');
const errorMessage = document.getElementById('error-message');

// Filter elements
const timeRangeSelect = document.getElementById('timeRange');
const minCommentsSelect = document.getElementById('minComments');
const minPointsSelect = document.getElementById('minPoints');
const queryInput = document.getElementById('query');

// Main function to fetch a random story
async function fetchRandomStory() {
  // Show loading state
  showLoading();
  
  // Build query parameters
  const params = new URLSearchParams({
    minComments: minCommentsSelect.value,
    minPoints: minPointsSelect.value,
    timeRange: timeRangeSelect.value
  });
  
  // Add query parameter if present
  const query = queryInput.value.trim();
  if (query) {
    params.append('query', query);
  }
  
  try {
    const response = await fetch(`/api/random-story?${params.toString()}`);
    
    if (!response.ok) {
      if (response.status === 404) {
        const data = await response.json();
        showError(data.error || 'No stories found matching your criteria.');
      } else {
        showError('Failed to fetch story. Please try again.');
      }
      return;
    }
    
    const story = await response.json();
    displayStory(story);
  } catch (error) {
    console.error('Error fetching story:', error);
    showError('Network error. Please check your connection.');
  }
}

// Display a story
function displayStory(story) {
  // Populate story data
  storyTitle.textContent = story.title;
  storyPoints.textContent = `${story.points} points`;
  storyComments.textContent = `${story.numComments} comments`;
  storyAuthor.textContent = `by ${story.author}`;
  
  // Format the date
  const createdDate = new Date(story.createdAt);
  const now = new Date();
  const diffMs = now - createdDate;
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24));
  
  let timeText;
  if (diffDays === 0) {
    timeText = 'today';
  } else if (diffDays === 1) {
    timeText = 'yesterday';
  } else if (diffDays < 30) {
    timeText = `${diffDays} days ago`;
  } else if (diffDays < 365) {
    const months = Math.floor(diffDays / 30);
    timeText = months === 1 ? '1 month ago' : `${months} months ago`;
  } else {
    const years = Math.floor(diffDays / 365);
    timeText = years === 1 ? '1 year ago' : `${years} years ago`;
  }
  storyTime.textContent = timeText;
  
  // Set links
  storyLink.href = story.url;
  hnLink.href = story.hnUrl;
  
  // Show the story card
  hideAll();
  storyCard.classList.remove('hidden');
}

// Show loading state
function showLoading() {
  hideAll();
  loading.classList.remove('hidden');
  randomizeBtn.disabled = true;
}

// Show error state
function showError(message) {
  hideAll();
  errorMessage.textContent = message;
  errorCard.classList.remove('hidden');
  randomizeBtn.disabled = false;
}

// Hide all state elements
function hideAll() {
  storyCard.classList.add('hidden');
  emptyState.classList.add('hidden');
  loading.classList.add('hidden');
  errorCard.classList.add('hidden');
  randomizeBtn.disabled = false;
}

// Add keyboard shortcut (Space or R to randomize)
document.addEventListener('keydown', (e) => {
  if ((e.code === 'Space' || e.code === 'KeyR') && !randomizeBtn.disabled) {
    // Don't trigger if user is typing in the search box
    if (document.activeElement !== queryInput) {
      e.preventDefault();
      fetchRandomStory();
    }
  }
});

// Allow Enter key in query input to trigger search
queryInput.addEventListener('keypress', (e) => {
  if (e.key === 'Enter' && !randomizeBtn.disabled) {
    fetchRandomStory();
  }
});

// Initialize: show empty state
hideAll();
emptyState.classList.remove('hidden');
