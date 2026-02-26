--
-- PostgreSQL database dump
--

-- Dumped from database version 17.0
-- Dumped by pg_dump version 17.0

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: products; Type: TABLE; Schema: public; Owner: shal
--

CREATE TABLE public.products (
    id integer NOT NULL,
    code character varying(50) NOT NULL,
    name character varying(100) NOT NULL,
    price_bungkus bigint NOT NULL,
    price_slop bigint DEFAULT 0,
    image_path text,
    category character varying(50) DEFAULT 'rokok'::character varying,
    updated_at timestamp with time zone DEFAULT now(),
    created_at timestamp with time zone DEFAULT now(),
    telegram_file_id text
);


ALTER TABLE public.products OWNER TO shal;

--
-- Name: products_id_seq; Type: SEQUENCE; Schema: public; Owner: shal
--

CREATE SEQUENCE public.products_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.products_id_seq OWNER TO shal;

--
-- Name: products_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: shal
--

ALTER SEQUENCE public.products_id_seq OWNED BY public.products.id;


--
-- Name: products id; Type: DEFAULT; Schema: public; Owner: shal
--

ALTER TABLE ONLY public.products ALTER COLUMN id SET DEFAULT nextval('public.products_id_seq'::regclass);


--
-- Data for Name: products; Type: TABLE DATA; Schema: public; Owner: shal
--

COPY public.products (id, code, name, price_bungkus, price_slop, image_path, category, updated_at, created_at, telegram_file_id) FROM stdin;
3	ga_bold	GA Bold	18000	0	img/ga_bold.jpg	rokok	2026-02-26 02:00:50.804403+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAOTaZ840-FwOCnfWKrHnSiNPrzfkRoAAgwQaxsDd_lUUCA7SaSrLPQBAAMCAAN3AAM6BA
15	surya_16	Surya 16	37000	0	img/surya_16.jpg	rokok	2026-02-26 02:10:13.279755+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAOlaZ87BXp2o3BdIhpNF9uDhDNCdLcAAlcPaxvWy_lUmq-mtO8SAAEkAQADAgADdwADOgQ
14	la_ice	LA Ice	35000	0	img/la_ice.jpg	rokok	2026-02-26 02:10:42.260674+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAOraZ87IiOgpP7BerPTWU4gb-8yVhAAAg4QaxsDd_lUm4_VqwZy0CsBAAMCAAN3AAM6BA
12	class_mild	Class Mild	30000	0	img/class_mild.jpg	rokok	2026-02-26 02:15:02.880677+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPDaZ88J9Q1xPWXjQ8FFXj95EoGZrAAAg8QaxsDd_lUkAfgjQcNQUABAAMCAAN3AAM6BA
9	country	Country	28000	0	img/country.jpg	rokok	2026-02-26 02:15:35.328802+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPGaZ88R5fEwAu1t2mNTi9NZrGFedMAAhAQaxsDd_lUKS0N74TmvsABAAMCAAN3AAM6BA
2	dte	DTE Filter	18000	0	img/dte_filter.jpg	rokok	2026-02-26 02:16:07.585797+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPMaZ88aGMQZDCd1jH6uxswEhbp7WkAAhEQaxsDd_lUcfdE-NTH5kkBAAMCAAN3AAM6BA
5	ga_click	GA Click	18000	0	img/ga_click.jpg	rokok	2026-02-26 02:16:35.438855+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPPaZ88hIdOp5cOg3oNDpKF2ayn_DkAAhIQaxsDd_lUj2-mkYuZooABAAMCAAN3AAM6BA
8	dji_sam_soe	Dji Sam Soe (234)	27000	0	img/dji_sam_soe.jpg	rokok	2026-02-26 02:17:57.973603+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPYaZ881oXyzTNgv3cVW2Lptu8O9TsAAhMQaxsDd_lU67d3Ja6z804BAAMCAAN3AAM6BA
16	la_bold	LA Bold	39000	0	img/la_bold.jpg	rokok	2026-02-26 02:18:20.194023+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAOfaZ86svuKiN-y1S1dlU_DqVcUs1QAAg0QaxsDd_lUS4uSvPZVGOEBAAMCAAN3AAM6BA
4	marlin	Marlin Bold	18000	0	img/marlin_bold.jpg	rokok	2026-02-26 02:18:44.563229+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPeaZ89BXWDQ0jNcbNCctxKhNy0JjwAAhUQaxsDd_lUn-2GJ1Xf4-kBAAMCAAN3AAM6BA
7	surya_12	Surya 12	27000	0	img/surya_12.jpg	rokok	2026-02-26 02:19:16.886723+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAOQaZ84hky36qCbJVpgyj-bNDcCEbUAAgsQaxsDd_lUcun_5PxiI0QBAAMCAAN3AAM6BA
10	pensil_cokelat	Pensil Cokelat	30000	0	img/pensil_cokelat.jpg	rokok	2026-02-26 02:19:29.051036+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPmaZ89MenhV_xtMnHdQzXyiyd5Bd4AAhgQaxsDd_lUpLCXyRqRkiUBAAMCAAN3AAM6BA
11	pensil_putih	Pensil Putih	30000	0	img/pensil_putih.jpg	rokok	2026-02-26 02:19:44.162136+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPnaZ89QOytJHEzDE4vI6USXZPIaWoAAhkQaxsDd_lUqp-hm-XARiABAAMCAAN3AAM6BA
17	malboro_black	Marlboro Black	40000	0	img/malboro_black.jpg	rokok	2026-02-26 02:20:07.058563+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPsaZ89V0JCNwYRgaQvcSkH-xxcr3QAAhoQaxsDd_lUD_o1Aefh1eMBAAMCAAN3AAM6BA
13	sampoerna_mild	Sampoerna Mild	35000	0	img/sampoerna_mild.jpg	rokok	2026-02-26 02:20:24.405343+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAPtaZ89aLYyw5v9Rb0hown_SzTBiSsAAhsQaxsDd_lUiAkv6eZflmIBAAMCAAN3AAM6BA
6	gg_merah	Gudang Garam Merah	20000	0	img/gudang_garam_merah.jpg	rokok	2026-02-26 02:20:57.004224+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAP2aZ89iUOdbYVZO7BK-2Jr3kfHtnEAAhwQaxsDd_lUuOzHCpD2KLoBAAMCAAN3AAM6BA
1	ale_bold	Ale Bold	17000	0	img/ale_bold.jpg	rokok	2026-02-26 02:24:32.623716+08	2026-02-17 01:46:29.725392+08	AgACAgUAAxkDAAMjaZQsevcLLg3TrjSEpom5NTF6-acAAqoMaxs24qlUa2TY3EqvZJwBAAMCAAN3AAM6BA
\.


--
-- Name: products_id_seq; Type: SEQUENCE SET; Schema: public; Owner: shal
--

SELECT pg_catalog.setval('public.products_id_seq', 17, true);


--
-- Name: products products_code_key; Type: CONSTRAINT; Schema: public; Owner: shal
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_code_key UNIQUE (code);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: public; Owner: shal
--

ALTER TABLE ONLY public.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: SCHEMA public; Type: ACL; Schema: -; Owner: pg_database_owner
--

GRANT ALL ON SCHEMA public TO shal;


--
-- PostgreSQL database dump complete
--

