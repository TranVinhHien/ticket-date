BEGIN;

-- =========================================
-- 1. ORGANIZERS (6 đơn vị tổ chức)
-- =========================================
INSERT INTO organizers (id, organization_name, description, logo_url, tax_code, address, status) VALUES
('10000000-0000-4000-8000-000000000001', 'YeaH1 Live Entertainment', 'Đơn vị sản xuất và tổ chức các đại nhạc hội, concert quy mô hàng đầu Việt Nam.', 'https://example.com/logos/yeah1-live.png', '0312345671', 'Quận 3, TP. Hồ Chí Minh', 'ACTIVE'),
('10000000-0000-4000-8000-000000000002', 'Viet Vision Entertainment', 'Nhà sản xuất chuỗi live concert nghệ thuật và âm nhạc đẳng cấp quốc tế.', 'https://example.com/logos/viet-vision.png', '0312345672', 'Quận 1, TP. Hồ Chí Minh', 'ACTIVE'),
('10000000-0000-4000-8000-000000000003', 'M-TP Entertainment', 'Công ty giải trí và tổ chức biểu diễn âm nhạc chuyên nghiệp.', 'https://example.com/logos/mtp-ent.png', '0312345673', 'Quận 7, TP. Hồ Chí Minh', 'ACTIVE'),
('10000000-0000-4000-8000-000000000004', 'Mây Lang Thang Show', 'Hệ thống sân khấu acoustic giữa thiên nhiên tại Đà Lạt, Hà Nội và TP.HCM.', 'https://example.com/logos/may-lang-thang.png', '5801234564', 'Phường 7, TP. Đà Lạt, Lâm Đồng', 'ACTIVE'),
('10000000-0000-4000-8000-000000000005', 'Vietnam Cultural & Arts Hub', 'Đơn vị tổ chức triển lãm nghệ thuật, sân khấu thực cảnh và hòa nhạc thính phòng.', 'https://example.com/logos/vn-arts-hub.png', '0109876545', 'Quận Hoàn Kiếm, Hà Nội', 'ACTIVE'),
('10000000-0000-4000-8000-000000000006', 'Tech & Sport Vietnam JSC', 'Đơn vị tổ chức hội nghị công nghệ, giải chạy marathon và sự kiện cộng đồng.', 'https://example.com/logos/tech-sport-vn.png', '0109876546', 'Quận Nam Từ Liêm, Hà Nội', 'ACTIVE')
ON CONFLICT (id) DO NOTHING;

-- =========================================
-- 2. VENUES (15 địa điểm tổ chức)
-- =========================================
INSERT INTO venues (id, organizer_id, name, address, city, country, map_url, latitude, longitude, capacity, description, status) VALUES
('20000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001', 'Công viên Vinhomes Grand Park', 'Đường Nguyễn Xiển, Long Thạnh Mỹ, TP. Thủ Đức', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.8411,106.8350', 10.8411000, 106.8350000, 35000, 'Không gian ngoài trời rộng lớn phù hợp cho đại nhạc hội quy mô hàng chục nghìn khán giả.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000002', 'Nhà hát Hòa Bình', '240 Đường 3 Tháng 2, Phường 12, Quận 10', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.7726,106.6798', 10.7726000, 106.6798000, 2300, 'Nhà hát lớn với hệ thống âm thanh, ánh sáng tiêu chuẩn cho các live concert.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000003', 'Sân vận động Quốc gia Mỹ Đình', 'Số 1 Lê Đức Thọ, Mỹ Đình, Nam Từ Liêm', 'Hà Nội', 'Vietnam', 'https://maps.google.com/?q=21.0205,105.7639', 21.0205000, 105.7639000, 40000, 'Sân vận động lớn nhất Việt Nam, chuyên tổ chức các concert và sự kiện thể thao tầm cỡ.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000004', '10000000-0000-4000-8000-000000000004', 'Đồi Mây Lang Thang', 'Hẻm 7B Hoàng Hoa Thám, Phường 10', 'Đà Lạt', 'Vietnam', 'https://maps.google.com/?q=11.9336,108.4581', 11.9336000, 108.4581000, 800, 'Sân khấu acoustic ngoài trời giữa rừng thông với tầm nhìn thung lũng Đà Lạt.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000005', '10000000-0000-4000-8000-000000000001', 'Phố đi bộ Nguyễn Huệ', 'Đường Nguyễn Huệ, Bến Nghé, Quận 1', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.7731,106.7030', 10.7731000, 106.7030000, 25000, 'Quảng trường trung tâm TP.HCM nơi diễn ra các lễ hội âm nhạc và văn hóa cộng đồng.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000006', '10000000-0000-4000-8000-000000000001', 'Nhà hát Bến Thành', '6 Mạc Đĩnh Chi, Bến Nghé, Quận 1', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.7836,106.7011', 10.7836000, 106.7011000, 1050, 'Nhà hát trung tâm Quận 1, không gian ấm cúng cho hài độc thoại và kịch nói.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000007', '10000000-0000-4000-8000-000000000005', 'Công viên Ấn Tượng Hội An', '200 Nguyễn Tri Phương, Cẩm Nam', 'Hội An', 'Vietnam', 'https://maps.google.com/?q=15.8758,108.3389', 15.8758000, 108.3389000, 3300, 'Sân khấu thực cảnh ngoài trời trên cồn Hến bên dòng sông Hoài.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000008', '10000000-0000-4000-8000-000000000006', 'Trung tâm Hội nghị Quốc gia (NCC)', 'Cổng số 1, Đại lộ Thăng Long, Mễ Trì, Nam Từ Liêm', 'Hà Nội', 'Vietnam', 'https://maps.google.com/?q=21.0056,105.7848', 21.0056000, 105.7848000, 3800, 'Tổ hợp hội nghị hiện đại bậc nhất cả nước cho các sự kiện công nghệ và doanh nghiệp.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000009', '10000000-0000-4000-8000-000000000006', 'Quảng trường Đông Kinh Nghĩa Thục', 'Số 7 Đinh Tiên Hoàng, Hàng Trống, Hoàn Kiếm', 'Hà Nội', 'Vietnam', 'https://maps.google.com/?q=21.0319,105.8516', 21.0319000, 105.8516000, 15000, 'Điểm xuất phát và về đích của các giải chạy đêm xuyên phố cổ Hà Nội.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000010', '10000000-0000-4000-8000-000000000005', 'Khán đài Pháo hoa Sông Hàn', 'Đường Trần Hưng Đạo, An Hải Bắc, Sơn Trà', 'Đà Nẵng', 'Vietnam', 'https://maps.google.com/?q=16.0772,108.2289', 16.0772000, 108.2289000, 10000, 'Khán đài chính bên bờ Đông sông Hàn phục vụ Lễ hội Pháo hoa Quốc tế Đà Nẵng.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000011', '10000000-0000-4000-8000-000000000005', 'Trung tâm Nghệ thuật Đương đại Gigamall', '240-242 Phạm Văn Đồng, Hiệp Bình Chánh, TP. Thủ Đức', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.8277,106.7212', 10.8277000, 106.7212000, 1200, 'Không gian trình chiếu 3D Mapping và triển lãm nghệ thuật đa giác quan 360 độ.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000012', '10000000-0000-4000-8000-000000000005', 'Rạp Xiếc Trung Ương', '67-69 Trần Nhân Tông, Lê Đại Hành, Hai Bà Trưng', 'Hà Nội', 'Vietnam', 'https://maps.google.com/?q=21.0168,105.8433', 21.0168000, 105.8433000, 1300, 'Sân khấu tròn truyền thống chuyên biểu diễn xiếc, ảo thuật và nghệ thuật tạp kỹ.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000013', '10000000-0000-4000-8000-000000000006', 'Nhà thi đấu Phú Thọ', '1 Lữ Gia, Phường 15, Quận 11', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.7695,106.6565', 10.7695000, 106.6565000, 5000, 'Nhà thi đấu đa năng thường xuyên đăng cai các giải đấu và sự kiện Esports quốc tế.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000014', '10000000-0000-4000-8000-000000000004', 'The Workshop Hub Thảo Điền', '28 Xuân Thủy, Thảo Điền, TP. Thủ Đức', 'TP. Hồ Chí Minh', 'Vietnam', 'https://maps.google.com/?q=10.8038,106.7336', 10.8038000, 106.7336000, 60, 'Không gian sáng tạo boutique chuyên tổ chức workshop thủ công và trải nghiệm cà phê.', 'ACTIVE'),
('20000000-0000-4000-8000-000000000015', '10000000-0000-4000-8000-000000000005', 'Nhà hát Lớn Hà Nội', 'Số 1 Tràng Tiền, Phan Chu Trinh, Hoàn Kiếm', 'Hà Nội', 'Vietnam', 'https://maps.google.com/?q=21.0243,105.8576', 21.0243000, 105.8576000, 600, 'Công trình kiến trúc di sản với chất lượng âm học hoàn hảo cho nhạc giao hưởng.', 'ACTIVE')
ON CONFLICT (id) DO NOTHING;

-- =========================================
-- 3. EVENTS (15 sự kiện mẫu)
-- =========================================
INSERT INTO events (id, organizer_id, venue_id, name, slug, description, poster_url, start_at, end_at, status) VALUES
(
    '30000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000001',
    'Anh Trai Vượt Ngàn Chông Gai – Encore Concert TP.HCM',
    'anh-trai-vuot-ngan-chong-gai-encore-tphcm',
    'Đêm diễn Encore hoành tráng quy tụ 33 Anh Tài cùng hệ thống sân khấu, ánh sáng, pháo hoa đẳng cấp quốc tế và những bản phối mới chưa từng công bố.',
    'https://example.com/posters/01-atvncg-encore.jpg',
    '2026-12-19 18:00:00+07',
    '2026-12-19 23:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000002',
    '10000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000002',
    'Hà Anh Tuấn Live Concert – Sketch A Rose',
    'ha-anh-tuan-live-concert-sketch-a-rose',
    'Hành trình âm nhạc đầy chất thơ của Hà Anh Tuấn cùng dàn nhạc giao hưởng và các khách mời đặc biệt, mang đến không gian lắng đọng và sang trọng.',
    'https://example.com/posters/02-sketch-a-rose.jpg',
    '2026-12-26 20:00:00+07',
    '2026-12-26 23:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000003',
    '10000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000003',
    'Sơn Tùng M-TP – Sky Tour 2027: Khởi Nguyên',
    'son-tung-mtp-sky-tour-2027-khoi-nguyen',
    'Sự trở lại bùng nổ tại sân vận động Mỹ Đình với những bản hit đình đám, dàn dựng vũ đạo mãn nhãn và trải nghiệm âm thanh chuẩn quốc tế dành cho cộng đồng Sky.',
    'https://example.com/posters/03-sky-tour-2027.jpg',
    '2027-01-16 19:00:00+07',
    '2027-01-16 22:30:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000004',
    '10000000-0000-4000-8000-000000000004',
    '20000000-0000-4000-8000-000000000004',
    'Mây Lang Thang – Đêm Nhạc Trịnh & Vũ.',
    'may-lang-thang-dem-nhac-trinh-va-vu',
    'Thưởng thức những giai điệu mộc mạc giữa tiết trời se lạnh của Đà Lạt, nơi âm nhạc acoustic hòa quyện cùng hoàng hôn phố núi.',
    'https://example.com/posters/04-may-lang-thang.jpg',
    '2026-12-20 17:00:00+07',
    '2026-12-20 20:30:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000005',
    '10000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000005',
    'HOZO International Music Festival 2026',
    'hozo-international-music-festival-2026',
    'Lễ hội âm nhạc quốc tế thường niên lớn nhất TP.HCM quy tụ các nghệ sĩ Indie, Rock, EDM trong nước và quốc tế cùng khu vực ẩm thực đa văn hóa.',
    'https://example.com/posters/05-hozo-festival.jpg',
    '2026-12-12 16:00:00+07',
    '2026-12-13 23:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000006',
    '10000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000006',
    'Sài Gòn Tếu – Stand-up Comedy: Đời Không Như Là Mơ',
    'sai-gon-teu-standup-comedy-doi-khong-nhu-la-mo',
    'Đêm hài độc thoại hoàn toàn mới với những góc nhìn dí dỏm, sâu cay về cuộc sống công sở, tình yêu và văn hóa giới trẻ Sài Gòn.',
    'https://example.com/posters/06-sai-gon-teu.jpg',
    '2026-12-27 19:30:00+07',
    '2026-12-27 22:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000007',
    '10000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000007',
    'Ký Ức Hội An – Phiên Bản Thực Cảnh Đặc Biệt',
    'ky-uc-hoi-an-phien-ban-thuc-canh-dac-biet',
    'Chương trình biểu diễn nghệ thuật thực cảnh quy tụ hơn 500 diễn viên trên sân khấu sông Hoài, tái hiện 400 năm thăng trầm của thương cảng Hội An.',
    'https://example.com/posters/07-ky-uc-hoi-an.jpg',
    '2027-01-02 19:30:00+07',
    '2027-01-02 21:15:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000008',
    '10000000-0000-4000-8000-000000000006',
    '20000000-0000-4000-8000-000000000008',
    'TechSummit Vietnam 2027 – AI & Cloud Native Era',
    'techsummit-vietnam-2027-ai-cloud-native',
    'Hội nghị công nghệ quy tụ hơn 40 diễn giả là CTO, Principal Engineer từ các tập đoàn công nghệ hàng đầu chia sẻ về GenAI, Kubernetes và kiến trúc phân tán.',
    'https://example.com/posters/08-techsummit-2027.jpg',
    '2027-03-18 08:30:00+07',
    '2027-03-19 17:30:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000009',
    '10000000-0000-4000-8000-000000000006',
    '20000000-0000-4000-8000-000000000009',
    'VnExpress Marathon Hanoi Midnight 2027',
    'vnexpress-marathon-hanoi-midnight-2027',
    'Giải chạy đêm đầy cảm xúc xuyên qua các tuyến phố di sản của thủ đô Hà Nội với 4 cự ly: 5km, 10km, 21km và 42km đạt chuẩn AIMS.',
    'https://example.com/posters/09-vnexpress-marathon.jpg',
    '2027-02-28 00:00:00+07',
    '2027-02-28 07:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000010',
    '10000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000010',
    'Lễ Hội Pháo Hoa Quốc Tế Đà Nẵng – DIFF 2027 (Khai Mạc)',
    'le-hoi-phao-hoa-quoc-te-da-nang-diff-2027',
    'Đêm khai mạc bùng nổ ánh sáng trên bầu trời sông Hàn với màn tranh tài giữa đội chủ nhà Việt Nam và đương kim vô địch quốc tế, kết hợp đại nhạc hội.',
    'https://example.com/posters/10-diff-danang-2027.jpg',
    '2027-05-29 19:30:00+07',
    '2027-05-29 22:30:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000011',
    '10000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000011',
    'Triển Lãm Nghệ Thuật Tương Tác Van Gogh & Monet',
    'trien-lam-nghe-thuat-tuong-tac-van-gogh-monet',
    'Bước vào thế giới kiệt tác hội họa Ấn tượng qua công nghệ trình chiếu 360 độ, hiệu ứng ánh sáng và âm thanh sống động bậc nhất Đông Nam Á.',
    'https://example.com/posters/11-vangogh-monet.jpg',
    '2026-12-15 09:00:00+07',
    '2027-03-15 21:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000012',
    '10000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000012',
    'Gala Xiếc & Ảo Thuật Mùa Xuân – Rạp Xiếc Trung Ương',
    'gala-xiec-ao-thuat-mua-xuan-rap-xiec-trung-uong',
    'Chương trình nghệ thuật đặc sắc dành cho gia đình và các em nhỏ với những màn nhào lộn trên không, xiếc thú và ảo thuật biến hóa kỳ ảo.',
    'https://example.com/posters/12-gala-xiec.jpg',
    '2027-01-24 19:30:00+07',
    '2027-01-24 21:30:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000013',
    '10000000-0000-4000-8000-000000000006',
    '20000000-0000-4000-8000-000000000013',
    'LCK Roadshow & Esports Fan Meeting Vietnam 2027',
    'lck-roadshow-esports-fan-meeting-vietnam-2027',
    'Sự kiện giao lưu trực tiếp cùng các tuyển thủ Liên Minh Huyền Thoại hàng đầu Hàn Quốc, kèm trận Showmatch 5v5 và bốc thăm quà tặng độc quyền.',
    'https://example.com/posters/13-lck-roadshow.jpg',
    '2027-04-10 13:00:00+07',
    '2027-04-10 20:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000014',
    '10000000-0000-4000-8000-000000000004',
    '20000000-0000-4000-8000-000000000014',
    'Workshop Pha Chế Specialty Coffee & Latte Art Thủ Công',
    'workshop-pha-che-specialty-coffee-latte-art',
    'Trải nghiệm 3 giờ thực hành Pour-over V60 và tạo hình Latte Art cùng chuyên gia Q-Grader, bao gồm nguyên liệu cà phê đặc sản và bánh ngọt.',
    'https://example.com/posters/14-coffee-workshop.jpg',
    '2026-12-21 09:00:00+07',
    '2026-12-21 12:00:00+07',
    'PUBLISHED'
),
(
    '30000000-0000-4000-8000-000000000015',
    '10000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000015',
    'Candlelight Concert: Tứ Quý Vivaldi & Nhạc Phim Ghibli',
    'candlelight-concert-tu-quy-vivaldi-ghibli',
    'Đêm hòa nhạc thính phòng dưới ánh sáng hàng nghìn ngọn nến lung linh tại Nhà hát Lớn Hà Nội, trình diễn bởi dàn dây Dàn nhạc Giao hưởng Quốc gia.',
    'https://example.com/posters/15-candlelight-vivaldi.jpg',
    '2027-01-10 20:00:00+07',
    '2027-01-10 21:45:00+07',
    'PUBLISHED'
)
ON CONFLICT (id) DO NOTHING;

-- =========================================
-- 4. TICKET TYPES (45 hạng vé - 3 hạng/sự kiện)
-- =========================================
INSERT INTO ticket_types (id, event_id, sku, name, description, price, currency, max_per_order, sale_start_at, sale_end_at, attributes, status) VALUES
-- Event 1: Anh Trai Vượt Ngàn Chông Gai
('40000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000001', 'ATVNCG-GA-01', 'GA Standing (Khu Đứng)', 'Khu vực đứng tự do gần sân khấu phụ, tự do di chuyển.', 800000, 'VND', 4, '2026-11-01 00:00:00+07', '2026-12-19 17:00:00+07', '{"zone": "GA", "seating": "Standing"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000001', 'ATVNCG-VIP-02', 'VIP Seated (Khán Đài Trung Tâm)', 'Ghế ngồi cố định tầm nhìn trực diện sân khấu chính, tặng kèm lightstick.', 2500000, 'VND', 4, '2026-11-01 00:00:00+07', '2026-12-19 17:00:00+07', '{"zone": "VIP", "seating": "Seated", "benefits": ["Lightstick", "Fast-track"]}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000001', 'ATVNCG-SVIP-03', 'X-VIP Soundcheck Package', 'Khu vực sát sân khấu + tham dự buổi Soundcheck + bộ quà tặng độc quyền.', 4500000, 'VND', 2, '2026-11-01 00:00:00+07', '2026-12-19 17:00:00+07', '{"zone": "X-VIP", "seating": "Seated", "benefits": ["Soundcheck", "Merch Set", "Lounge"]}', 'ACTIVE'),

-- Event 2: Hà Anh Tuấn
('40000000-0000-4000-8000-000000000004', '30000000-0000-4000-8000-000000000002', 'HAT-SAR-01', 'Hạng Hoa Hồng (Lầu)', 'Ghế ngồi tầng lầu tầm nhìn bao quát toàn bộ sân khấu.', 1800000, 'VND', 4, '2026-11-01 00:00:00+07', '2026-12-26 19:00:00+07', '{"zone": "Balcony", "seating": "Seated"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000005', '30000000-0000-4000-8000-000000000002', 'HAT-SAR-02', 'Hạng Thảo Mộc (Trệt)', 'Ghế ngồi tầng trệt khu vực trung tâm âm thanh chuẩn mực.', 3200000, 'VND', 4, '2026-11-01 00:00:00+07', '2026-12-26 19:00:00+07', '{"zone": "Orchestra", "seating": "Seated"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000006', '30000000-0000-4000-8000-000000000002', 'HAT-SAR-03', 'Hạng Sketch A Rose (VIP)', 'Hàng ghế đầu sát sân khấu, tặng kèm đĩa CD có chữ ký và hoa hồng lưu niệm.', 5500000, 'VND', 2, '2026-11-01 00:00:00+07', '2026-12-26 19:00:00+07', '{"zone": "VIP", "seating": "Seated", "benefits": ["Signed CD", "Rose Gift"]}', 'ACTIVE'),

-- Event 3: Sơn Tùng M-TP
('40000000-0000-4000-8000-000000000007', '30000000-0000-4000-8000-000000000003', 'SKY27-CAT3-01', 'CAT 3 (Khán Đài C)', 'Ghế ngồi khán đài C với màn hình LED cỡ lớn hỗ trợ.', 950000, 'VND', 4, '2026-11-15 00:00:00+07', '2027-01-16 18:00:00+07', '{"zone": "CAT 3", "seating": "Seated"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000008', '30000000-0000-4000-8000-000000000003', 'SKY27-FANZ-02', 'Sky Fanzone (Sân Cỏ)', 'Khu vực đứng sát đường catwalk chữ T, hòa mình cùng không khí sôi động.', 2200000, 'VND', 4, '2026-11-15 00:00:00+07', '2027-01-16 18:00:00+07', '{"zone": "Fanzone", "seating": "Standing"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000009', '30000000-0000-4000-8000-000000000003', 'SKY27-VVIP-03', 'Sky Lounge VVIP', 'Khu vực VIP có mái che, đồ uống miễn phí, ưu tiên check-in cổng riêng.', 4900000, 'VND', 2, '2026-11-15 00:00:00+07', '2027-01-16 18:00:00+07', '{"zone": "VVIP", "seating": "Seated", "benefits": ["VIP Lounge", "Merchandise"]}', 'ACTIVE'),

-- Event 4: Mây Lang Thang Đà Lạt
('40000000-0000-4000-8000-000000000010', '30000000-0000-4000-8000-000000000004', 'MLT-DL-01', 'Vé Mây Chiều (Standard)', 'Ghế gỗ ngắm hoàng hôn, bao gồm 1 phần nước tự chọn.', 650000, 'VND', 6, '2026-11-10 00:00:00+07', '2026-12-20 16:00:00+07', '{"zone": "Standard", "drink_included": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000011', '30000000-0000-4000-8000-000000000004', 'MLT-DL-02', 'Vé Sương Mai (VIP)', 'Vị trí trung tâm gần sân khấu, bao gồm nước uống và khăn choàng ấm.', 1100000, 'VND', 4, '2026-11-10 00:00:00+07', '2026-12-20 16:00:00+07', '{"zone": "VIP", "drink_included": true, "gift": "Shawl"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000012', '30000000-0000-4000-8000-000000000004', 'MLT-DL-03', 'Vé Bầu Trời (Super VIP)', 'Hàng ghế đầu tiên giao lưu trực tiếp nghệ sĩ, kèm set trà bánh Đà Lạt.', 1600000, 'VND', 2, '2026-11-10 00:00:00+07', '2026-12-20 16:00:00+07', '{"zone": "Super VIP", "drink_included": true, "tea_set": true}', 'ACTIVE'),

-- Event 5: HOZO Festival
('40000000-0000-4000-8000-000000000013', '30000000-0000-4000-8000-000000000005', 'HOZO-DAY1-01', 'Vé 1 Ngày (Day Pass)', 'Tham gia toàn bộ hoạt động âm nhạc và ẩm thực trong 1 ngày bất kỳ.', 350000, 'VND', 6, '2026-11-01 00:00:00+07', '2026-12-12 15:00:00+07', '{"pass_type": "1-Day", "seating": "Standing"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000014', '30000000-0000-4000-8000-000000000005', 'HOZO-2DAY-02', 'Vé 2 Ngày (Weekend Pass)', 'Trải nghiệm trọn vẹn cả 2 đêm diễn bùng nổ của lễ hội.', 600000, 'VND', 4, '2026-11-01 00:00:00+07', '2026-12-12 15:00:00+07', '{"pass_type": "2-Day", "seating": "Standing"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000015', '30000000-0000-4000-8000-000000000005', 'HOZO-VIP-03', 'HOZO VIP Deck', 'Khu vực khán đài nâng cao view thẳng sân khấu, quầy bar riêng và lối vào ưu tiên.', 1500000, 'VND', 4, '2026-11-01 00:00:00+07', '2026-12-12 15:00:00+07', '{"pass_type": "2-Day VIP", "benefits": ["Elevated Deck", "Fast-track"]}', 'ACTIVE'),

-- Event 6: Sài Gòn Tếu
('40000000-0000-4000-8000-000000000016', '30000000-0000-4000-8000-000000000006', 'SGT-BAL-01', 'Vé Tếu Vui (Tầng Lầu)', 'Ghế ngồi tầng lầu, âm thanh rõ nét, giá tiết kiệm.', 350000, 'VND', 6, '2026-11-10 00:00:00+07', '2026-12-27 19:00:00+07', '{"zone": "Balcony", "age_limit": "16+"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000017', '30000000-0000-4000-8000-000000000006', 'SGT-STD-02', 'Vé Tếu Kháy (Tầng Trệt)', 'Ghế ngồi tầng trệt khu vực giữa nhà hát.', 550000, 'VND', 4, '2026-11-10 00:00:00+07', '2026-12-27 19:00:00+07', '{"zone": "Standard", "age_limit": "16+"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000018', '30000000-0000-4000-8000-000000000006', 'SGT-VIP-03', 'Vé Tếu Sát Sườn (Front Row)', '3 hàng ghế đầu tiên, cơ hội tương tác trực tiếp với diễn viên hài.', 850000, 'VND', 4, '2026-11-10 00:00:00+07', '2026-12-27 19:00:00+07', '{"zone": "Front Row", "age_limit": "16+"}', 'ACTIVE'),

-- Event 7: Ký Ức Hội An
('40000000-0000-4000-8000-000000000019', '30000000-0000-4000-8000-000000000007', 'KUHA-ECO-01', 'Hạng ECO (Khán Đài Tiêu Chuẩn)', 'Đã bao gồm vé vào cổng Công viên Ấn Tượng Hội An.', 600000, 'VND', 6, '2026-11-01 00:00:00+07', '2027-01-02 19:00:00+07', '{"zone": "ECO", "park_entry": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000020', '30000000-0000-4000-8000-000000000007', 'KUHA-HIGH-02', 'Hạng HIGH (Vị Trí Cao Trung Tâm)', 'Tầm nhìn toàn cảnh sân khấu thực cảnh 25.000m2.', 750000, 'VND', 6, '2026-11-01 00:00:00+07', '2027-01-02 19:00:00+07', '{"zone": "HIGH", "park_entry": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000021', '30000000-0000-4000-8000-000000000007', 'KUHA-VIP-03', 'Hạng VIP (Có Mái Che & Trà Bánh)', 'Khán đài VIP trung tâm có mái che, phục vụ trà thảo mộc và bánh truyền thống.', 1200000, 'VND', 4, '2026-11-01 00:00:00+07', '2027-01-02 19:00:00+07', '{"zone": "VIP", "roofed": true, "snacks": true}', 'ACTIVE'),

-- Event 8: TechSummit Vietnam 2027
('40000000-0000-4000-8000-000000000022', '30000000-0000-4000-8000-000000000008', 'TECH27-STU-01', 'Student / Academic Pass', 'Vé ưu đãi dành cho sinh viên và giảng viên (cần xuất trình thẻ khi check-in).', 450000, 'VND', 2, '2026-11-20 00:00:00+07', '2027-03-17 23:59:00+07', '{"tier": "Student", "days": 2}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000023', '30000000-0000-4000-8000-000000000008', 'TECH27-PRO-02', 'Standard Developer Pass', 'Tham dự toàn bộ phiên hội thảo 2 ngày, teabreak và khu vực triển lãm.', 1500000, 'VND', 5, '2026-11-20 00:00:00+07', '2027-03-17 23:59:00+07', '{"tier": "Standard", "days": 2, "swag_kit": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000024', '30000000-0000-4000-8000-000000000008', 'TECH27-EXEC-03', 'Executive & Speaker Dinner Pass', 'Quyền lợi VIP + tiệc tối Networking cùng diễn giả và lãnh đạo công nghệ.', 4200000, 'VND', 2, '2026-11-20 00:00:00+07', '2027-03-17 23:59:00+07', '{"tier": "Executive", "networking_dinner": true}', 'ACTIVE'),

-- Event 9: VnExpress Marathon
('40000000-0000-4000-8000-000000000025', '30000000-0000-4000-8000-000000000009', 'VMM27-10K-01', 'BIB Cự ly 10KM', 'Bao gồm Race-kit, áo thi đấu, chip tính giờ và huy chương hoàn thành.', 850000, 'VND', 4, '2026-11-01 00:00:00+07', '2027-02-15 23:59:00+07', '{"distance": "10KM", "race_kit": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000026', '30000000-0000-4000-8000-000000000009', 'VMM27-21K-02', 'BIB Half Marathon (21KM)', 'Bao gồm Race-kit, áo finisher, bảo hiểm và huy chương.', 1150000, 'VND', 4, '2026-11-01 00:00:00+07', '2027-02-15 23:59:00+07', '{"distance": "21KM", "race_kit": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000027', '30000000-0000-4000-8000-000000000009', 'VMM27-42K-03', 'BIB Full Marathon (42KM)', 'Cự ly thử thách nhất với áo Finisher độc quyền 42KM.', 1450000, 'VND', 4, '2026-11-01 00:00:00+07', '2027-02-15 23:59:00+07', '{"distance": "42KM", "finisher_shirt": true}', 'ACTIVE'),

-- Event 10: DIFF 2027 Đà Nẵng
('40000000-0000-4000-8000-000000000028', '30000000-0000-4000-8000-000000000010', 'DIFF27-B3-01', 'Khán Đài B3 (Tiêu Chuẩn)', 'Vị trí thoáng đãng ngắm trọn vẹn pháo hoa tầm cao và tầm thấp.', 800000, 'VND', 6, '2026-12-01 00:00:00+07', '2027-05-29 18:00:00+07', '{"stand": "B3", "seating": "Seated"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000029', '30000000-0000-4000-8000-000000000010', 'DIFF27-A2-02', 'Khán Đài A2 (Trung Tâm)', 'Khu vực khán đài gần sân khấu nghệ thuật và điểm bắn chính.', 1500000, 'VND', 4, '2026-12-01 00:00:00+07', '2027-05-29 18:00:00+07', '{"stand": "A2", "seating": "Seated"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000030', '30000000-0000-4000-8000-000000000010', 'DIFF27-VIP-03', 'Khán Đài A-VIP', 'Vị trí đẹp nhất trực diện mặt sông Hàn, phục vụ nước uống và lối đi riêng.', 3000000, 'VND', 4, '2026-12-01 00:00:00+07', '2027-05-29 18:00:00+07', '{"stand": "A-VIP", "benefits": ["Refreshments", "VIP Gate"]}', 'ACTIVE'),

-- Event 11: Triển lãm Van Gogh & Monet
('40000000-0000-4000-8000-000000000031', '30000000-0000-4000-8000-000000000011', 'VG-CHILD-01', 'Vé Trẻ Em / Học Sinh', 'Áp dụng cho trẻ em dưới 1m4 và học sinh có thẻ.', 190000, 'VND', 6, '2026-11-15 00:00:00+07', '2027-03-15 20:00:00+07', '{"visitor": "Child/Student"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000032', '30000000-0000-4000-8000-000000000011', 'VG-ADULT-02', 'Vé Tiêu Chuẩn (Người Lớn)', 'Tham quan toàn bộ 16 không gian nghệ thuật tương tác đa giác quan.', 320000, 'VND', 6, '2026-11-15 00:00:00+07', '2027-03-15 20:00:00+07', '{"visitor": "Adult"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000033', '30000000-0000-4000-8000-000000000011', 'VG-VIP-03', 'Vé VIP + Workshop Vẽ Tranh', 'Bao gồm vé tham quan không giới hạn thời gian và 1 buổi vẽ tranh màu nước.', 590000, 'VND', 4, '2026-11-15 00:00:00+07', '2027-03-15 20:00:00+07', '{"visitor": "VIP", "painting_workshop": true}', 'ACTIVE'),

-- Event 12: Gala Xiếc
('40000000-0000-4000-8000-000000000034', '30000000-0000-4000-8000-000000000012', 'XIEC-STD-01', 'Vé Tiêu Chuẩn', 'Ghế ngồi khu vực khán đài B-C.', 200000, 'VND', 8, '2026-11-25 00:00:00+07', '2027-01-24 19:00:00+07', '{"zone": "Standard"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000035', '30000000-0000-4000-8000-000000000012', 'XIEC-VIP-02', 'Vé VIP Trung Tâm', 'Ghế ngồi hàng thấp sát sân khấu tròn, tầm nhìn trực diện.', 350000, 'VND', 6, '2026-11-25 00:00:00+07', '2027-01-24 19:00:00+07', '{"zone": "VIP"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000036', '30000000-0000-4000-8000-000000000012', 'XIEC-FAM-03', 'Combo Gia Đình (4 Vé VIP)', 'Gói tiết kiệm cho cả gia đình 4 người kèm bỏng ngô và nước.', 1200000, 'VND', 2, '2026-11-25 00:00:00+07', '2027-01-24 19:00:00+07', '{"bundle": "4 VIP", "snacks": true}', 'ACTIVE'),

-- Event 13: LCK Roadshow
('40000000-0000-4000-8000-000000000037', '30000000-0000-4000-8000-000000000013', 'LCK27-TIER2-01', 'Hạng Tier 2 (Khán Đài Trên)', 'Tham dự sự kiện, nhận túi quà cổ vũ tiêu chuẩn.', 600000, 'VND', 4, '2026-12-01 00:00:00+07', '2027-04-10 12:00:00+07', '{"tier": "Tier 2"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000038', '30000000-0000-4000-8000-000000000013', 'LCK27-TIER1-02', 'Hạng Tier 1 (Sân Đấu)', 'Ghế ngồi khu vực gần sân khấu thi đấu, tặng áo thun sự kiện.', 1200000, 'VND', 4, '2026-12-01 00:00:00+07', '2027-04-10 12:00:00+07', '{"tier": "Tier 1", "jersey": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000039', '30000000-0000-4000-8000-000000000013', 'LCK27-HI5-03', 'VIP Hi-Touch & Fan Sign', 'Hàng ghế đầu + đặc quyền giao lưu ký tặng trực tiếp cùng tuyển thủ.', 2800000, 'VND', 2, '2026-12-01 00:00:00+07', '2027-04-10 12:00:00+07', '{"tier": "VIP", "benefits": ["Hi-Touch", "Fan Sign"]}', 'ACTIVE'),

-- Event 14: Workshop Cà Phê
('40000000-0000-4000-8000-000000000040', '30000000-0000-4000-8000-000000000014', 'COF-SOLO-01', 'Vé Cá Nhân (1 Người)', 'Bao gồm toàn bộ hạt cà phê đặc sản, sữa và dụng cụ thực hành tại chỗ.', 490000, 'VND', 4, '2026-11-15 00:00:00+07', '2026-12-21 08:00:00+07', '{"participants": 1, "materials_included": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000041', '30000000-0000-4000-8000-000000000014', 'COF-COUPLE-02', 'Vé Cặp Đôi (2 Người)', 'Trải nghiệm cùng bạn bè hoặc người thương với chi phí ưu đãi.', 890000, 'VND', 2, '2026-11-15 00:00:00+07', '2026-12-21 08:00:00+07', '{"participants": 2, "materials_included": true}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000042', '30000000-0000-4000-8000-000000000014', 'COF-PRO-03', 'Vé VIP + Mang Về Bộ Phễu V60', 'Thực hành cùng chuyên gia và mang về bộ phễu lọc gốm V60 + 250g hạt rang.', 1250000, 'VND', 2, '2026-11-15 00:00:00+07', '2026-12-21 08:00:00+07', '{"participants": 1, "take_home_kit": true}', 'ACTIVE'),

-- Event 15: Candlelight Concert
('40000000-0000-4000-8000-000000000043', '30000000-0000-4000-8000-000000000015', 'CNDL-Z3-01', 'Zone C (Tầng 2)', 'Khu vực tầng 2 nhìn toàn cảnh ánh nến lung linh trên sân khấu.', 750000, 'VND', 4, '2026-11-20 00:00:00+07', '2027-01-10 19:00:00+07', '{"zone": "Zone C"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000044', '30000000-0000-4000-8000-000000000015', 'CNDL-Z2-02', 'Zone B (Tầng 1 Trung Tâm)', 'Âm thanh thính phòng mộc mạc và rõ nét nhất tại tầng 1.', 1250000, 'VND', 4, '2026-11-20 00:00:00+07', '2027-01-10 19:00:00+07', '{"zone": "Zone B"}', 'ACTIVE'),
('40000000-0000-4000-8000-000000000045', '30000000-0000-4000-8000-000000000015', 'CNDL-Z1-03', 'Zone A (VIP Sát Sân Khấu)', '3 hàng ghế đầu tiên, cảm nhận trọn vẹn từng cung bậc nhạc cụ dây.', 1950000, 'VND', 2, '2026-11-20 00:00:00+07', '2027-01-10 19:00:00+07', '{"zone": "Zone A VIP"}', 'ACTIVE')
ON CONFLICT (id) DO NOTHING;








-- =========================================
-- 4. IMAGE URL REPLACEMENTS (web-researched)
-- =========================================
-- Note: 5 organizer logos below are generated monogram fallbacks, NOT official logos.
-- Replace those five URLs when official brand assets are provided/located.

UPDATE organizers SET logo_url = 'https://ui-avatars.com/api/?name=YeaH1&background=6D28D9&color=FFFFFF&size=512&bold=true' WHERE id = '10000000-0000-4000-8000-000000000001';
UPDATE organizers SET logo_url = 'https://ui-avatars.com/api/?name=Viet+Vision&background=0F766E&color=FFFFFF&size=512&bold=true' WHERE id = '10000000-0000-4000-8000-000000000002';
UPDATE organizers SET logo_url = 'https://img.tripi.vn/cdn-cgi/image/width%3D700%2Cheight%3D700/https%3A/gcs.tripi.vn/public-tripi/tripi-feed/img/474600YMj/m-tp-entertainment-1170596.jpg' WHERE id = '10000000-0000-4000-8000-000000000003';
UPDATE organizers SET logo_url = 'https://ui-avatars.com/api/?name=May+Lang+Thang&background=64748B&color=FFFFFF&size=512&bold=true' WHERE id = '10000000-0000-4000-8000-000000000004';
UPDATE organizers SET logo_url = 'https://ui-avatars.com/api/?name=Vietnam+Arts+Hub&background=9D174D&color=FFFFFF&size=512&bold=true' WHERE id = '10000000-0000-4000-8000-000000000005';
UPDATE organizers SET logo_url = 'https://ui-avatars.com/api/?name=Tech+Sport+Vietnam&background=1D4ED8&color=FFFFFF&size=512&bold=true' WHERE id = '10000000-0000-4000-8000-000000000006';

-- Event poster / representative image URLs. Some are related-event or thematic images,
-- not the exact poster for the future-dated sample event.

UPDATE events SET poster_url = 'https://techcombank.com/content/dam/techcombank/public-site/articles/blog/anh-trai-vuot-ngan-chong-gai-concert-2026-03.jpg' WHERE id = '30000000-0000-4000-8000-000000000001';
UPDATE events SET poster_url = 'https://static.elle.vn/img/zHUo9IJ98zT-20NMvkA8KpiSW16hVIEU4D9CSQZjO3s/rs%3Afit%3A0%3A0/min-height%3A300/plain/http%3A/www.elle.vn/app/uploads/2025/03/07/646738/1-concert-ha-anh-tuan.jpg%40webp' WHERE id = '30000000-0000-4000-8000-000000000002';
UPDATE events SET poster_url = 'https://media.techz.vn/media2019/upload/2019/07/11/image-techz-1562811147.jpg' WHERE id = '30000000-0000-4000-8000-000000000003';
UPDATE events SET poster_url = 'https://s3.nexpando.vn/nexbus/may-lthang/82/medium_Acoustic_tr_A_n_m_A_y_a64a4bffd6.png' WHERE id = '30000000-0000-4000-8000-000000000004';
UPDATE events SET poster_url = 'https://images.squarespace-cdn.com/content/v1/636c871fe5a2a15f811e9d86/1730998719382-JIH6DAI73X76DRVNQIVM/Screenshot%2B2024-11-07%2Bat%2B11.53.59%E2%80%AFAM.png' WHERE id = '30000000-0000-4000-8000-000000000005';
UPDATE events SET poster_url = 'https://img.cand.com.vn/resize/800x800/NewFiles/Images/2025/05/30/1_2-1748596823377.jpg' WHERE id = '30000000-0000-4000-8000-000000000006';
UPDATE events SET poster_url = 'https://bizweb.dktcdn.net/100/101/075/articles/show-thuc-canh-ki-uc-hoi-an.jpg?v=1559297495227' WHERE id = '30000000-0000-4000-8000-000000000007';
UPDATE events SET poster_url = 'https://res.cloudinary.com/startup-grind/image/upload/c_fill%2Cdpr_2.0%2Cf_auto%2Cg_center%2Ch_1080%2Cq_100%2Cw_1080/v1/gcs/platform-data-cncf/events/blob_KoSheII' WHERE id = '30000000-0000-4000-8000-000000000008';
UPDATE events SET poster_url = 'https://irace-web.s3.ap-southeast-1.amazonaws.com/photos/events/2025/11/06/event-vnexpress-marathon-hanoi-midnight-2025-banner.jpeg?v=122403' WHERE id = '30000000-0000-4000-8000-000000000009';
UPDATE events SET poster_url = 'https://sun-ecommerce-cdn.azureedge.net/ecommerce/service-sites/thumbnail/SunGroup/D%E1%BB%B1%20%C3%A1n/DIFF/DIFF%202025/20477/image-thumb__20477__1600/%E1%BA%A2nh%20thumb.jpg' WHERE id = '30000000-0000-4000-8000-000000000010';
UPDATE events SET poster_url = 'https://theme.hstatic.net/200000815177/1001237592/14/custompage_gioithieu_banner01_mb.jpg?v=3042' WHERE id = '30000000-0000-4000-8000-000000000011';
UPDATE events SET poster_url = 'https://uploads-ssl.webflow.com/6173aa1bfd82711c106c922c/62a9c990880e7f8bc3065383_61d54c773e3a453a72b89f95_screenshot_1641368678.png' WHERE id = '30000000-0000-4000-8000-000000000012';
UPDATE events SET poster_url = 'https://cdnvtfamily.keeng.vn/media/file-from-web/send-post-491100-69c0e51fc07af.jpg?v=166477' WHERE id = '30000000-0000-4000-8000-000000000013';
UPDATE events SET poster_url = 'https://bluetokaicoffee.com/cdn/shop/files/espresso_brewing_and_latte_art_website_3.jpg?v=1768983336' WHERE id = '30000000-0000-4000-8000-000000000014';
UPDATE events SET poster_url = 'https://www.gasteizhoy.com/wp-content/uploads/2024/07/Las-Cuatro-Estaciones-de-Vivaldi.jpg' WHERE id = '30000000-0000-4000-8000-000000000015';




COMMIT;

