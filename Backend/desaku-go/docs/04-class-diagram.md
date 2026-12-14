# 04. Class Diagram

Go tidak punya kelas. Padanannya di proyek ini adalah **struct beserta metodenya** dan **interface**. Diagram memakai notasi kelas supaya mudah dibaca. Sumber: `app/models/models.go`, `app/services/*.go`, `app/enums/enums.go`.

## 1. Model domain (lapisan data)

```mermaid
classDiagram
    class User {
        +int ID
        +string Name
        +string NIK
        +string KK
        +UserRole Role
        +VerificationStatus VerificationStatus
        +time DisabledAt
        +IsResident() bool
        +IsVerified() bool
        +IsStaff() bool
        +HasFullAccess() bool
        +IsSuperAdmin() bool
        +IsDisabled() bool
        +NIKMasked() string
        +ContactEmailVerified() bool
    }
    class Activity {
        +int ID
        +string Title
        +time StartsAt
        +int Quota
        +ActivityStatus Status
        +CancelDeadline() time
        +CanCancel() bool
        +IsCancelled() bool
        +IsPast() bool
    }
    class ActivityRegistration {
        +int UserID
        +int ActivityID
        +RegistrationStatus Status
        +time RegisteredAt
        +time CancelledAt
    }
    class AidProgram {
        +string Name
        +string[] Requirements
        +FormField[] FormFields
        +string[] RequiredDocuments
        +time PeriodStart
        +time PeriodEnd
        +bool IsActive
        +IsOpen() bool
    }
    class FormField {
        +string Key
        +string Label
        +FieldKind Kind
        +string[] Options
    }
    class AidApplication {
        +map Data
        +ApplicationStatus Status
        +string StatusReason
        +time SubmittedAt
    }
    class ApplicationStatusHistory {
        +ApplicationStatus Status
        +string Reason
        +int ChangedBy
    }
    class ApplicationDocument {
        +string Label
        +string OriginalName
        +string Path
        +int Size
    }
    class News {
        +string Title
        +NewsCategory Category
        +time PublishedAt
    }
    class Notification {
        +string ID
        +NotifType Type
        +time ReadAt
        +Read() bool
    }
    class Delivery {
        +string Channel
        +string Kind
        +string Status
        +int Attempts
        +string Fallback
    }
    class ActivityLog {
        +string Action
        +string Description
    }
    class PersonalAccessToken {
        +string TokenHash
        +time LastUsedAt
    }

    User "1" --> "*" ActivityRegistration
    Activity "1" --> "*" ActivityRegistration
    User "1" --> "*" AidApplication
    AidProgram "1" --> "*" AidApplication
    AidProgram "1" *-- "*" FormField : disimpan sebagai JSON
    AidApplication "1" *-- "*" ApplicationStatusHistory
    AidApplication "1" *-- "*" ApplicationDocument
    User "1" --> "*" News : penulis
    User "1" --> "*" Notification
    User "1" --> "*" PersonalAccessToken
    User "1" --> "*" ActivityLog : admin
    User "1" --> "*" Delivery
```

## 2. Enum (nilai tetap)

```mermaid
classDiagram
    class UserRole {
        <<enumeration>>
        RESIDENT
        SUPER_ADMIN
        ADMIN
        CONTENT_ADMIN
    }
    class VerificationStatus {
        <<enumeration>>
        PENDING
        VERIFIED
        REJECTED
    }
    class ApplicationStatus {
        <<enumeration>>
        SENT
        VERIFYING
        NEEDS_FIX
        APPROVED
        REJECTED
    }
    class ActivityStatus {
        <<enumeration>>
        PUBLISHED
        CANCELLED
    }
    class RegistrationStatus {
        <<enumeration>>
        REGISTERED
        CANCELLED
    }
    class NewsCategory {
        <<enumeration>>
        BERITA
        PENGUMUMAN
    }
    class NotifType {
        <<enumeration>>
        ACTIVITY
        AID
        NEWS
        ACCOUNT
    }
    class FieldKind {
        <<enumeration>>
        TEXT
        NUMBER
        MULTILINE
        CHOICE
    }
```

`ApplicationStatus` punya metode `IsFinal()` (benar untuk `APPROVED` dan `REJECTED`), `RequiresReason()`, `Label()` untuk teks Indonesia, dan `Color()` untuk grafik. Fungsi `AdminChoices()` menyebut status yang boleh dipilih admin.

## 3. Lapisan service

Semua aturan bisnis ada di service. Controller REST dan resolver GraphQL hanya memanggilnya.

```mermaid
classDiagram
    class Services {
        +DB
        +Auth AuthService
        +OTP OTPService
        +Profile ProfileService
        +News NewsService
        +Activities ActivityService
        +Aid AidService
        +Residents ResidentService
        +Admins AdminUserService
        +Dashboard DashboardService
        +System SystemService
        +Delivery DeliveryService
        +Notifications NotificationService
        +Logs LogService
        +Storage Storage
        +FCM FCM
    }
    class AuthService {
        +Register()
        +Login()
        +AdminLogin()
        +ForgotPassword()
        +ResetPassword()
        +IssueToken()
        +Authenticate()
        +Logout()
    }
    class ActivityService {
        +List()
        +Get()
        +Mine()
        +Register()
        +Cancel()
        +Create()
        +Update()
        +Delete()
        +CancelByAdmin()
        +Participants()
    }
    class AidService {
        +ListPrograms()
        +GetProgram()
        +Submit()
        +Resubmit()
        +ChangeStatus()
        +CreateProgram()
        +UpdateProgram()
        +DeleteProgram()
        +AdminListApplications()
        +DocumentFile()
    }
    class ResidentService {
        +List()
        +Get()
        +Approve()
        +Reject()
    }
    class AdminUserService {
        +Search()
        +Create()
        +Update()
        +SetDisabled()
        +ResetPassword()
        +Delete()
    }
    class NotificationService {
        +Notify()
        +NotifyTarget()
        +NotifyExternal()
        +NotifyTargetExternal()
        +Broadcast()
        +List()
        +MarkRead()
        +MarkAllRead()
    }
    class DeliveryService {
        +ToChannels()
        +ToFirst()
        +SendOTP()
        +Run()
        +ProcessDue()
        +Retry()
        +Stats()
    }
    class Sender {
        <<interface>>
        +Channel() string
        +Send(ctx, to, subject, body) error
    }
    class LogSender
    class SMTPSender
    class GatewaySender
    class DashboardService {
        +Get(days, full)
    }
    class SystemService {
        +Info()
    }
    class LogService {
        +Record()
    }

    Services *-- AuthService
    Services *-- ActivityService
    Services *-- AidService
    Services *-- ResidentService
    Services *-- AdminUserService
    Services *-- NotificationService
    Services *-- DeliveryService
    Services *-- DashboardService
    Services *-- SystemService
    Services *-- LogService
    NotificationService --> DeliveryService : antre pesan
    AuthService --> DeliveryService : SendOTP
    ActivityService --> NotificationService
    AidService --> NotificationService
    AidService --> LogService
    ResidentService --> NotificationService
    DeliveryService o-- Sender
    Sender <|.. LogSender
    Sender <|.. SMTPSender
    Sender <|.. GatewaySender
```

Pola yang dipakai:
- **Layered architecture.** Route → controller/resolver → service → model.
- **Dependency injection manual.** `services.New(db, options)` merakit semua service. Tidak ada kerangka DI.
- **Strategy.** `Sender` adalah interface. Saluran email dan WhatsApp bisa ditukar antara `LogSender` (pengembangan), `SMTPSender`, dan `GatewaySender` hanya lewat konfigurasi.
- **Outbox/antrean.** Pesan disimpan di tabel `deliveries` dulu, lalu diproses pekerja.
