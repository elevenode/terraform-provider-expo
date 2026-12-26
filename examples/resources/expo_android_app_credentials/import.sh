# Use the EAS app ID and Android package name. Match the existing Play
# submission key and build credentials in configuration before applying.
# If EAS manages signing, set lifecycle.ignore_changes = [build_credentials].
terraform import expo_android_app_credentials.this '00000000-0000-0000-0000-000000000000/com.example.myapp'
