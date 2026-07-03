@echo off
cd /d %~dp0
echo [INFO] Adding all changes...
git add .
echo [INFO] Committing...
git commit -m "Update: %date% %time%"
echo [INFO] Pushing to Gitee...
git push origin main
echo [INFO] Done!
pause
