import Icon from './Icon.jsx'
import './ConfirmModal.css'

export default function ConfirmModal({
  isOpen,
  title = 'Konfirmasi Tindakan',
  message = 'Apakah Anda yakin ingin melanjutkan tindakan ini?',
  confirmText = 'Konfirmasi',
  cancelText = 'Batal',
  variant = 'danger', // 'danger' | 'warning' | 'info'
  loading = false,
  onConfirm,
  onClose,
}) {
  if (!isOpen) return null

  const getIconName = () => {
    switch (variant) {
      case 'warning':
        return 'error'
      case 'info':
        return 'inbox'
      case 'danger':
      default:
        return 'trash'
    }
  }

  return (
    <div className="confirm-backdrop" onClick={loading ? undefined : onClose}>
      <div className={`confirm-card variant-${variant}`} onClick={(e) => e.stopPropagation()}>
        <button
          type="button"
          className="confirm-close-btn"
          onClick={onClose}
          disabled={loading}
          title="Tutup"
        >
          <Icon name="close" size={16} />
        </button>

        <div className="confirm-body">
          <div className={`confirm-icon-badge badge-${variant}`}>
            <Icon name={getIconName()} size={24} />
          </div>

          <div className="confirm-text-wrap">
            <h3 className="confirm-title">{title}</h3>
            <p className="confirm-message">{message}</p>
          </div>
        </div>

        <div className="confirm-footer">
          <button
            type="button"
            className="btn confirm-cancel-btn"
            onClick={onClose}
            disabled={loading}
          >
            {cancelText}
          </button>
          <button
            type="button"
            className={`btn confirm-action-btn action-${variant}`}
            onClick={onConfirm}
            disabled={loading}
          >
            {loading ? (
              <>
                <span className="confirm-spinner" />
                <span>Memproses…</span>
              </>
            ) : (
              <span>{confirmText}</span>
            )}
          </button>
        </div>
      </div>
    </div>
  )
}
