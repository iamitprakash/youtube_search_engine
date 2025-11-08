// YouTube Search Engine JavaScript

document.addEventListener('DOMContentLoaded', function() {
    // Add animation delays to video cards
    const videoCards = document.querySelectorAll('.video-card');
    videoCards.forEach((card, index) => {
        card.style.setProperty('--i', index);
    });

    // Focus search input on page load
    const searchInput = document.querySelector('.search-input, .search-input-header');
    if (searchInput && window.location.pathname === '/') {
        searchInput.focus();
    }

    // Handle form submissions with loading states
    const searchForms = document.querySelectorAll('.search-form, .search-form-header');
    searchForms.forEach(form => {
        form.addEventListener('submit', function(e) {
            const button = form.querySelector('.search-button, .search-button-header');
            const input = form.querySelector('.search-input, .search-input-header');
            
            if (input.value.trim() === '') {
                e.preventDefault();
                showToast('Please enter a search query', 'error');
                return;
            }

            // Add loading state
            if (button) {
                button.innerHTML = '<i class="fas fa-spinner fa-spin"></i> Searching...';
                button.disabled = true;
            }
        });
    });

    // Smooth scroll to results
    if (window.location.search.includes('q=') && document.querySelector('.results-container')) {
        setTimeout(() => {
            document.querySelector('.results-info').scrollIntoView({ 
                behavior: 'smooth', 
                block: 'start' 
            });
        }, 100);
    }

    // Add keyboard shortcuts
    document.addEventListener('keydown', function(e) {
        // Focus search on '/' key
        if (e.key === '/' && !e.target.matches('input, textarea')) {
            e.preventDefault();
            const searchInput = document.querySelector('.search-input, .search-input-header');
            if (searchInput) {
                searchInput.focus();
                searchInput.select();
            }
        }
        
        // Clear search on Escape
        if (e.key === 'Escape' && e.target.matches('.search-input, .search-input-header')) {
            e.target.value = '';
        }
    });
});

// Share video function
function shareVideo(videoId, title) {
    const url = `https://www.youtube.com/watch?v=${videoId}`;
    
    if (navigator.share) {
        // Use native sharing if available
        navigator.share({
            title: title,
            text: `Check out this video: ${title}`,
            url: url
        }).catch(err => {
            console.log('Error sharing:', err);
            fallbackShare(url, title);
        });
    } else {
        fallbackShare(url, title);
    }
}

// Fallback share function
function fallbackShare(url, title) {
    if (navigator.clipboard) {
        navigator.clipboard.writeText(url).then(() => {
            showToast('Video link copied to clipboard!', 'success');
        }).catch(() => {
            showShareModal(url, title);
        });
    } else {
        showShareModal(url, title);
    }
}

// Show share modal
function showShareModal(url, title) {
    const modal = document.createElement('div');
    modal.className = 'share-modal';
    modal.innerHTML = `
        <div class="share-modal-content">
            <div class="share-modal-header">
                <h3>Share Video</h3>
                <button class="share-modal-close" onclick="this.closest('.share-modal').remove()">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="share-modal-body">
                <p class="share-title">${title}</p>
                <div class="share-url-container">
                    <input type="text" value="${url}" class="share-url" readonly>
                    <button class="copy-url-btn" onclick="copyShareUrl(this)">
                        <i class="fas fa-copy"></i>
                    </button>
                </div>
                <div class="share-buttons">
                    <a href="https://twitter.com/intent/tweet?url=${encodeURIComponent(url)}&text=${encodeURIComponent(title)}" 
                       target="_blank" class="share-btn twitter">
                        <i class="fab fa-twitter"></i> Twitter
                    </a>
                    <a href="https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(url)}" 
                       target="_blank" class="share-btn facebook">
                        <i class="fab fa-facebook"></i> Facebook
                    </a>
                    <a href="mailto:?subject=${encodeURIComponent(title)}&body=${encodeURIComponent(url)}" 
                       class="share-btn email">
                        <i class="fas fa-envelope"></i> Email
                    </a>
                </div>
            </div>
        </div>
        <div class="share-modal-overlay" onclick="this.closest('.share-modal').remove()"></div>
    `;
    
    document.body.appendChild(modal);
    
    // Focus the URL input
    setTimeout(() => {
        const urlInput = modal.querySelector('.share-url');
        urlInput.select();
    }, 100);
}

// Copy share URL
function copyShareUrl(button) {
    const input = button.previousElementSibling;
    input.select();
    
    try {
        document.execCommand('copy');
        showToast('Link copied to clipboard!', 'success');
    } catch (err) {
        showToast('Failed to copy link', 'error');
    }
}

// Toast notification system
function showToast(message, type = 'info') {
    // Remove existing toasts
    const existingToasts = document.querySelectorAll('.toast');
    existingToasts.forEach(toast => toast.remove());
    
    const toast = document.createElement('div');
    toast.className = `toast toast-${type}`;
    
    const icon = type === 'success' ? 'fa-check-circle' : 
                 type === 'error' ? 'fa-exclamation-triangle' : 
                 'fa-info-circle';
    
    toast.innerHTML = `
        <i class="fas ${icon}"></i>
        <span>${message}</span>
    `;
    
    document.body.appendChild(toast);
    
    // Animate in
    setTimeout(() => toast.classList.add('show'), 100);
    
    // Remove after delay
    setTimeout(() => {
        toast.classList.remove('show');
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

// Add CSS for modal and toast (injected via JavaScript)
const additionalStyles = `
<style>
.share-modal {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    z-index: 1000;
    display: flex;
    align-items: center;
    justify-content: center;
    animation: fadeIn 0.3s ease;
}

.share-modal-overlay {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.5);
    backdrop-filter: blur(4px);
}

.share-modal-content {
    position: relative;
    background: white;
    border-radius: 16px;
    max-width: 500px;
    width: 90%;
    max-height: 90vh;
    overflow: hidden;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
    animation: scaleIn 0.3s ease;
}

@keyframes scaleIn {
    from { transform: scale(0.9); opacity: 0; }
    to { transform: scale(1); opacity: 1; }
}

.share-modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px;
    border-bottom: 1px solid #eee;
}

.share-modal-header h3 {
    margin: 0;
    font-size: 1.2rem;
    font-weight: 600;
}

.share-modal-close {
    background: none;
    border: none;
    font-size: 1.2rem;
    cursor: pointer;
    padding: 5px;
    border-radius: 50%;
    transition: background 0.3s ease;
}

.share-modal-close:hover {
    background: #f0f0f0;
}

.share-modal-body {
    padding: 20px;
}

.share-title {
    font-weight: 500;
    margin-bottom: 15px;
    color: #333;
    line-height: 1.4;
}

.share-url-container {
    display: flex;
    margin-bottom: 20px;
    border: 1px solid #ddd;
    border-radius: 8px;
    overflow: hidden;
}

.share-url {
    flex: 1;
    padding: 12px;
    border: none;
    background: #f8f9fa;
    font-size: 0.9rem;
    outline: none;
}

.copy-url-btn {
    padding: 12px 16px;
    background: #ff4757;
    color: white;
    border: none;
    cursor: pointer;
    transition: background 0.3s ease;
}

.copy-url-btn:hover {
    background: #ff3742;
}

.share-buttons {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
    gap: 10px;
}

.share-btn {
    padding: 12px;
    text-decoration: none;
    border-radius: 8px;
    text-align: center;
    font-weight: 500;
    transition: transform 0.3s ease, box-shadow 0.3s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
}

.share-btn:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.share-btn.twitter {
    background: #1da1f2;
    color: white;
}

.share-btn.facebook {
    background: #4267B2;
    color: white;
}

.share-btn.email {
    background: #34495e;
    color: white;
}

.toast {
    position: fixed;
    top: 20px;
    right: 20px;
    background: white;
    padding: 16px 20px;
    border-radius: 8px;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
    display: flex;
    align-items: center;
    gap: 12px;
    z-index: 1001;
    transform: translateX(400px);
    opacity: 0;
    transition: all 0.3s ease;
    border-left: 4px solid #007bff;
}

.toast.show {
    transform: translateX(0);
    opacity: 1;
}

.toast-success {
    border-left-color: #28a745;
}

.toast-error {
    border-left-color: #dc3545;
}

.toast-success i {
    color: #28a745;
}

.toast-error i {
    color: #dc3545;
}

.toast i {
    color: #007bff;
}

@media (max-width: 480px) {
    .share-modal-content {
        width: 95%;
    }
    
    .share-buttons {
        grid-template-columns: 1fr;
    }
    
    .toast {
        right: 10px;
        left: 10px;
        transform: translateY(-100px);
    }
    
    .toast.show {
        transform: translateY(0);
    }
}
</style>
`;

document.head.insertAdjacentHTML('beforeend', additionalStyles);
