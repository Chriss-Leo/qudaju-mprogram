import type { GroupCardData } from "../mocks/group-cards";
import type { RegistrationStatus } from "../stores/meetups";

export function registrationView(group: GroupCardData, status?: RegistrationStatus) {
  const reviewed = group.admission === "局主审核";
  const paid = group.fund > 0;
  const rule = reviewed
    ? paid ? "审核通过后可查看集合细节，付款成功后才占名额。" : "审核通过后占名额，并可查看集合细节。"
    : paid ? "无需审核，付款成功后占名额并可查看集合细节。" : "无需审核，提交后占名额并可查看集合细节。";
  const canSeeMeeting = status === "joined" || status === "ongoing" || (reviewed && status === "payment");
  const meeting = canSeeMeeting ? "本机演示，暂无具体集合点。"
    : reviewed ? "审核通过后可查看集合细节" : paid ? "付款成功后可查看集合细节" : "报名成功后可查看集合细节";
  const steps = ["已提交", ...(reviewed ? ["局主审核"] : []), ...(paid ? ["付款"] : []), "报名成功"];
  return { rule, meeting, canSeeMeeting, steps };
}
